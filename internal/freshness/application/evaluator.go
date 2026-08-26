package application

import (
	"net/http"
	"time"

	fresh "github.com/enterprise-labs/http-origin-shield/internal/freshness/domain"
	codec "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/application"
)

type Evaluator struct {
	DefaultTTL time.Duration
	Now        func() time.Time
}

func (e Evaluator) FromResponse(h http.Header, requestStarted, responseReceived time.Time) (fresh.Metadata, error) {
	d, err := codec.ParseCacheControl(h.Values("Cache-Control"))
	if err != nil {
		return fresh.Metadata{}, err
	}
	date, ok := codec.ParseHTTPDate(h.Get("Date"))
	if !ok {
		date = responseReceived
	}
	apparentAge := responseReceived.Sub(date)
	if apparentAge < 0 {
		apparentAge = 0
	}
	corrected := apparentAge + responseReceived.Sub(requestStarted)
	age := codec.ParseAge(h.Get("Age"))
	if age > corrected {
		corrected = age
	}
	ttl := e.DefaultTTL
	if d.SharedMaxAge != nil {
		ttl = *d.SharedMaxAge
	} else if d.MaxAge != nil {
		ttl = *d.MaxAge
	} else if expires, ok := codec.ParseHTTPDate(h.Get("Expires")); ok {
		ttl = expires.Sub(date)
		if ttl < 0 {
			ttl = 0
		}
	}
	return fresh.Metadata{StoredAt: responseReceived, ResponseDate: date, FreshFor: ttl, InitialAge: corrected, StaleWhileRevalidate: d.StaleWhileRevalidate, StaleIfError: d.StaleIfError, MustRevalidate: d.MustRevalidate}, nil
}

func (e Evaluator) Evaluate(m fresh.Metadata) fresh.Evaluation {
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now()
	}
	age := m.InitialAge + now.Sub(m.StoredAt)
	if age < 0 {
		age = 0
	}
	stale := age - m.FreshFor
	if stale <= 0 {
		return fresh.Evaluation{State: fresh.Fresh, Age: age}
	}
	if !m.MustRevalidate && stale <= m.StaleWhileRevalidate {
		return fresh.Evaluation{State: fresh.StaleRevalidate, Age: age, StaleFor: stale}
	}
	if stale <= m.StaleIfError {
		return fresh.Evaluation{State: fresh.StaleIfError, Age: age, StaleFor: stale}
	}
	return fresh.Evaluation{State: fresh.Expired, Age: age, StaleFor: stale}
}

func ClientForcesRevalidation(r *http.Request) bool {
	d, err := codec.ParseCacheControl(r.Header.Values("Cache-Control"))
	return err == nil && (d.NoCache || (d.MaxAge != nil && *d.MaxAge == 0))
}
