package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	admission "github.com/enterprise-labs/http-origin-shield/internal/admission/application"
	keyadapter "github.com/enterprise-labs/http-origin-shield/internal/cachekey/adapter"
	keyapp "github.com/enterprise-labs/http-origin-shield/internal/cachekey/application"
	freshadapter "github.com/enterprise-labs/http-origin-shield/internal/freshness/adapter"
	freshapp "github.com/enterprise-labs/http-origin-shield/internal/freshness/application"
	fresh "github.com/enterprise-labs/http-origin-shield/internal/freshness/domain"
	codecadapter "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/adapter"
	codecapp "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/application"
	revaladapter "github.com/enterprise-labs/http-origin-shield/internal/revalidation/adapter"
	revalapp "github.com/enterprise-labs/http-origin-shield/internal/revalidation/application"
	reval "github.com/enterprise-labs/http-origin-shield/internal/revalidation/domain"
	routingapp "github.com/enterprise-labs/http-origin-shield/internal/routing/application"
	storageapp "github.com/enterprise-labs/http-origin-shield/internal/storage/application"
	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
	tenantapp "github.com/enterprise-labs/http-origin-shield/internal/tenant/application"
	upstreamadapter "github.com/enterprise-labs/http-origin-shield/internal/upstream/adapter"
	upstreamapp "github.com/enterprise-labs/http-origin-shield/internal/upstream/application"
)

type Shield struct {
	Config    Config
	Router    *routingapp.Router
	Tenants   *tenantapp.Manager
	Keys      keyapp.Builder
	Vary      *keyadapter.VaryIndex
	Freshness freshapp.Evaluator
	Store     storage.Store
	Admission *admission.Sketch
	Pool      *upstreamapp.Pool
	Transport *upstreamadapter.Transport
	Coalescer *revalapp.Coalescer
	Metrics   *Metrics
	Logger    *slog.Logger
}

func (s *Shield) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Metrics.Requests.Add(1)
	if err := codecadapter.ValidateRequest(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.Metrics.Bypass.Add(1)
		s.proxyUncached(w, r, "BYPASS")
		return
	}
	tenant, err := s.Tenants.Resolve(r.Context(), r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	base, cacheCandidate, err := s.Keys.Base(r, tenant.ID, s.Config.AllowAuthorization)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !cacheCandidate || r.Header.Get("Range") != "" && strings.Contains(r.Header.Get("Range"), ",") {
		s.Metrics.Bypass.Add(1)
		s.proxyUncached(w, r, "BYPASS")
		return
	}
	fields := s.Vary.Get(base.String())
	variant := s.Keys.Variant(base, fields, r.Header)
	entry, found, err := s.Store.Get(r.Context(), variant.String())
	if err != nil {
		s.Logger.Error("cache read failed", "error", err)
		found = false
	}
	if found {
		eval := s.Freshness.Evaluate(entry.Freshness)
		if freshapp.ClientForcesRevalidation(r) {
			eval.State = fresh.Expired
		}
		switch eval.State {
		case fresh.Fresh:
			s.Metrics.Hits.Add(1)
			s.serveEntry(w, r, entry, eval, "HIT")
			return
		case fresh.StaleRevalidate:
			s.Metrics.Stale.Add(1)
			s.Coalescer.Background(variant.String(), func(ctx context.Context) reval.Result {
				return s.fetch(ctx, r, base.String(), variant.String(), &entry)
			})
			s.serveEntry(w, r, entry, eval, "STALE")
			return
		}
	}
	s.Metrics.Misses.Add(1)
	result := s.Coalescer.Do(r.Context(), variant.String(), func(ctx context.Context) reval.Result {
		return s.fetch(ctx, r, base.String(), variant.String(), optionalEntry(found, entry))
	})
	if result.Err != nil {
		if found {
			eval := s.Freshness.Evaluate(entry.Freshness)
			if eval.State == fresh.StaleIfError {
				s.Metrics.Stale.Add(1)
				w.Header().Add("Warning", `111 origin-shield "Revalidation failed"`)
				s.serveEntry(w, r, entry, eval, "STALE-IF-ERROR")
				return
			}
		}
		http.Error(w, "origin unavailable", http.StatusBadGateway)
		return
	}
	s.serveEntry(w, r, result.Entry, s.Freshness.Evaluate(result.Entry.Freshness), result.CacheStatus)
}

func optionalEntry(ok bool, e storage.Entry) *storage.Entry {
	if !ok {
		return nil
	}
	return &e
}

func (s *Shield) fetch(ctx context.Context, in *http.Request, baseKey, lookupKey string, previous *storage.Entry) reval.Result {
	s.Metrics.OriginRequests.Add(1)
	route, err := s.Router.Match(ctx, in)
	if err != nil {
		return reval.Result{Err: err}
	}
	endpoint, release, err := s.Pool.Acquire(ctx)
	if err != nil {
		s.Metrics.OriginErrors.Add(1)
		return reval.Result{Err: err}
	}
	defer release()
	origin, err := url.Parse(route.Origin)
	if err != nil {
		return reval.Result{Err: fmt.Errorf("route origin: %w", err)}
	}
	conditional := make(http.Header)
	if previous != nil {
		conditional = revaladapter.Conditional(*previous)
	}
	originRequest := in
	if in.Method == http.MethodHead {
		originRequest = in.Clone(ctx)
		originRequest.Method = http.MethodGet
	}
	started := time.Now().UTC()
	resp, err := s.Transport.Do(ctx, origin, originRequest, conditional)
	received := time.Now().UTC()
	if err != nil {
		endpoint.Failure()
		s.Metrics.OriginErrors.Add(1)
		return reval.Result{Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusInternalServerError && previous != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		endpoint.Failure()
		s.Metrics.OriginErrors.Add(1)
		return reval.Result{Err: fmt.Errorf("origin returned %s", resp.Status)}
	}
	endpoint.Success()
	if resp.StatusCode == http.StatusNotModified && previous != nil {
		updated := revaladapter.Merge304(previous.Clone(), resp.Header)
		metadata, err := s.Freshness.FromResponse(updated.Header, started, received)
		if err != nil {
			return reval.Result{Err: err}
		}
		updated.Freshness = metadata
		updated.StoredAt = received
		if err := s.Store.Put(ctx, updated); err != nil {
			return reval.Result{Err: fmt.Errorf("store revalidated entry: %w", err)}
		}
		return reval.Result{Entry: updated, CacheStatus: "REVALIDATED"}
	}
	body, err := storageapp.ReadBounded(ctx, resp.Body, s.Config.MaxObjectBytes)
	if err != nil {
		return reval.Result{Err: err}
	}
	entry, cacheable, err := s.makeEntry(in, baseKey, lookupKey, resp, body, started, received)
	if err != nil {
		return reval.Result{Err: err}
	}
	if !cacheable {
		return reval.Result{Entry: entry, CacheStatus: "BYPASS"}
	}
	decision := s.Admission.Observe(entry.Key, entry.Size())
	if decision.Admit {
		if err := s.Store.Put(ctx, entry); err != nil {
			return reval.Result{Err: fmt.Errorf("store origin response: %w", err)}
		}
	}
	return reval.Result{Entry: entry, CacheStatus: "MISS"}
}

func (s *Shield) makeEntry(in *http.Request, baseKey, lookupKey string, resp *http.Response, body []byte, started, received time.Time) (storage.Entry, bool, error) {
	header := resp.Header.Clone()
	codecadapter.StripHopByHop(header)
	directives, err := codecapp.ParseCacheControl(header.Values("Cache-Control"))
	if err != nil {
		return storage.Entry{}, false, err
	}
	cacheable := resp.StatusCode == 200 || resp.StatusCode == 203 || resp.StatusCode == 204 || resp.StatusCode == 206 || resp.StatusCode == 300 || resp.StatusCode == 301 || resp.StatusCode == 404 || resp.StatusCode == 405 || resp.StatusCode == 410 || resp.StatusCode == 414 || resp.StatusCode == 501
	if directives.NoStore || directives.Private || header.Get("Set-Cookie") != "" || in.Header.Get("Authorization") != "" && !directives.Public {
		cacheable = false
	}
	vary, err := s.Keys.ParseVary(header.Get("Vary"))
	if err != nil {
		cacheable = false
		vary = nil
	}
	base, _, _ := s.Keys.Base(in, s.tenantID(in), s.Config.AllowAuthorization)
	variant := s.Keys.Variant(base, vary, in.Header)
	if len(vary) > 0 {
		s.Vary.Set(baseKey, vary)
	}
	metadata, err := s.Freshness.FromResponse(header, started, received)
	if err != nil {
		return storage.Entry{}, false, err
	}
	key := variant.String()
	if len(vary) == 0 {
		key = lookupKey
	}
	entry := storage.Entry{Key: key, BaseKey: baseKey, Tenant: s.tenantID(in), Status: resp.StatusCode, Header: header, Body: body, Vary: vary, SurrogateKeys: strings.Fields(header.Get("Surrogate-Key")), Freshness: metadata, StoredAt: received}
	return entry, cacheable, nil
}

func (s *Shield) tenantID(r *http.Request) string {
	value := r.Header.Get(s.Config.TenantHeader)
	if value == "" {
		return "default"
	}
	return value
}

func (s *Shield) serveEntry(w http.ResponseWriter, r *http.Request, entry storage.Entry, eval fresh.Evaluation, status string) {
	codecadapter.CopyEndToEnd(w.Header(), entry.Header)
	w.Header().Set("Age", strconv.FormatInt(int64(eval.Age/time.Second), 10))
	w.Header().Set("X-Cache", status)
	w.Header().Set("Via", "1.1 origin-shield")
	if freshadapter.NotModified(r, entry.Header.Get("ETag"), entry.Header.Get("Last-Modified")) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := entry.Body
	responseStatus := entry.Status
	if rangeValue := r.Header.Get("Range"); rangeValue != "" && entry.Status == http.StatusOK {
		parsed, err := codecapp.ParseSingleRange(rangeValue, int64(len(body)))
		if err != nil {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(body)))
			http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		body = body[parsed.Start : parsed.End+1]
		responseStatus = http.StatusPartialContent
		w.Header().Set("Content-Range", codecapp.ContentRange(parsed, int64(len(entry.Body))))
		w.Header().Set("Accept-Ranges", "bytes")
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(responseStatus)
	if r.Method != http.MethodHead {
		n, _ := w.Write(body)
		s.Metrics.BytesServed.Add(uint64(n))
	}
}

func (s *Shield) proxyUncached(w http.ResponseWriter, r *http.Request, status string) {
	route, err := s.Router.Match(r.Context(), r)
	if err != nil {
		http.Error(w, "no route", http.StatusBadGateway)
		return
	}
	origin, err := url.Parse(route.Origin)
	if err != nil {
		http.Error(w, "invalid origin", 500)
		return
	}
	endpoint, release, err := s.Pool.Acquire(r.Context())
	if err != nil {
		http.Error(w, "origin busy", 503)
		return
	}
	defer release()
	s.Metrics.OriginRequests.Add(1)
	resp, err := s.Transport.Do(r.Context(), origin, r, nil)
	if err != nil {
		endpoint.Failure()
		s.Metrics.OriginErrors.Add(1)
		http.Error(w, "origin unavailable", 502)
		return
	}
	defer resp.Body.Close()
	endpoint.Success()
	codecadapter.CopyEndToEnd(w.Header(), resp.Header)
	w.Header().Set("X-Cache", status)
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		n, _ := io.Copy(w, io.LimitReader(resp.Body, s.Config.MaxObjectBytes+1))
		s.Metrics.BytesServed.Add(uint64(n))
	}
}

func IsOriginError(err error) bool {
	return err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}
