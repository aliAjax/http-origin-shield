package application

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	routing "github.com/enterprise-labs/http-origin-shield/internal/routing/domain"
)

type Router struct {
	mu       sync.Mutex
	current  atomic.Pointer[routing.Version]
	versions map[int64]routing.Version
}

func NewRouter(origin string, ttl time.Duration) *Router {
	r := &Router{versions: make(map[int64]routing.Version)}
	v := routing.Version{Number: 1, CreatedAt: time.Now().UTC(), Routes: []routing.Route{{ID: "default", Host: "*", PathPrefix: "/", Origin: origin, DefaultTTL: ttl, Enabled: true}}}
	r.current.Store(&v)
	r.versions[v.Number] = v
	return r
}

func (r *Router) Match(_ context.Context, req *http.Request) (routing.Route, error) {
	v := r.current.Load()
	if v == nil {
		return routing.Route{}, fmt.Errorf("router unconfigured")
	}
	host := strings.ToLower(strings.Split(req.Host, ":")[0])
	candidates := append([]routing.Route(nil), v.Routes...)
	sort.SliceStable(candidates, func(i, j int) bool { return len(candidates[i].PathPrefix) > len(candidates[j].PathPrefix) })
	for _, route := range candidates {
		if route.Enabled && (route.Host == "*" || strings.EqualFold(route.Host, host)) && strings.HasPrefix(req.URL.Path, route.PathPrefix) {
			return route, nil
		}
	}
	return routing.Route{}, fmt.Errorf("no route for %s%s", host, req.URL.Path)
}

func (r *Router) Publish(_ context.Context, routes []routing.Route) (routing.Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current := r.current.Load()
	next := int64(1)
	if current != nil {
		next = current.Number + 1
	}
	v := routing.Version{Number: next, CreatedAt: time.Now().UTC(), Routes: append([]routing.Route(nil), routes...)}
	if err := v.Validate(); err != nil {
		return routing.Version{}, fmt.Errorf("validate version: %w", err)
	}
	r.versions[next] = v
	copyV := v
	r.current.Store(&copyV)
	return v, nil
}

func (r *Router) Rollback(_ context.Context, number int64) (routing.Version, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.versions[number]
	if !ok {
		return routing.Version{}, fmt.Errorf("version %d not found", number)
	}
	current := r.current.Load()
	next := int64(1)
	if current != nil {
		next = current.Number + 1
	}
	v.Number = next
	v.CreatedAt = time.Now().UTC()
	r.versions[next] = v
	copyV := v
	r.current.Store(&copyV)
	return v, nil
}

func (r *Router) Current() routing.Version {
	v := r.current.Load()
	if v == nil {
		return routing.Version{}
	}
	return *v
}
