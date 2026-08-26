package application

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	admissionapp "github.com/enterprise-labs/http-origin-shield/internal/admission/application"
	admissiondomain "github.com/enterprise-labs/http-origin-shield/internal/admission/domain"
	keyadapter "github.com/enterprise-labs/http-origin-shield/internal/cachekey/adapter"
	keyapp "github.com/enterprise-labs/http-origin-shield/internal/cachekey/application"
	freshapp "github.com/enterprise-labs/http-origin-shield/internal/freshness/application"
	platformadapter "github.com/enterprise-labs/http-origin-shield/internal/platform/adapter"
	platforminfra "github.com/enterprise-labs/http-origin-shield/internal/platform/infrastructure"
	purgeadapter "github.com/enterprise-labs/http-origin-shield/internal/purge/adapter"
	purgeapp "github.com/enterprise-labs/http-origin-shield/internal/purge/application"
	revalapp "github.com/enterprise-labs/http-origin-shield/internal/revalidation/application"
	routingadapter "github.com/enterprise-labs/http-origin-shield/internal/routing/adapter"
	routingapp "github.com/enterprise-labs/http-origin-shield/internal/routing/application"
	storageadapter "github.com/enterprise-labs/http-origin-shield/internal/storage/adapter"
	storageapp "github.com/enterprise-labs/http-origin-shield/internal/storage/application"
	tenantadapter "github.com/enterprise-labs/http-origin-shield/internal/tenant/adapter"
	tenantapp "github.com/enterprise-labs/http-origin-shield/internal/tenant/application"
	upstreamadapter "github.com/enterprise-labs/http-origin-shield/internal/upstream/adapter"
	upstreamapp "github.com/enterprise-labs/http-origin-shield/internal/upstream/application"
)

type Runtime struct {
	Config  Config
	Handler http.Handler
	Shield  *Shield
	Ready   *platforminfra.Readiness
	Logger  *slog.Logger
}

func BuildRuntime(c Config, logger *slog.Logger) (*Runtime, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	memory := storageadapter.NewMemory(c.MemoryBytes)
	disk, err := storageadapter.OpenDisk(c.DiskPath, c.DiskBytes)
	if err != nil {
		return nil, fmt.Errorf("open disk storage: %w", err)
	}
	store := &storageapp.Tiered{Memory: memory, Disk: disk, PromoteBytes: c.MemoryBytes / 8}
	pool, err := upstreamapp.NewPool([]string{c.DefaultOrigin}, c.OriginConcurrency)
	if err != nil {
		return nil, err
	}
	router := routingapp.NewRouter(c.DefaultOrigin, c.DefaultTTL)
	tenants := tenantapp.NewManager(c.TenantHeader, c.DiskBytes)
	metrics := &Metrics{}
	coalescer := revalapp.NewCoalescer()
	coalescer.OnJoin = func() { metrics.Coalesced.Add(1) }
	shield := &Shield{Config: c, Router: router, Tenants: tenants, Keys: keyapp.Builder{MaxVary: c.MaxVaryFields}, Vary: keyadapter.NewVaryIndex(), Freshness: freshapp.Evaluator{DefaultTTL: c.DefaultTTL}, Store: store, Admission: admissionapp.NewSketch(4096, admissiondomain.Policy{MinimumFrequency: 1, MaximumObjectBytes: c.MaxObjectBytes}), Pool: pool, Transport: upstreamadapter.NewTransport(c.OriginTimeout), Coalescer: coalescer, Metrics: metrics, Logger: logger}
	ready := &platforminfra.Readiness{}
	ready.Set(true)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !ready.Ready() {
			http.Error(w, "not ready", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		metrics.WritePrometheus(w)
	})
	routes := routingadapter.Handler{Router: router}
	purges := purgeadapter.Handler{Service: purgeapp.Service{Store: store}}
	tenantHandler := tenantadapter.Handler{Manager: tenants}
	admin := http.NewServeMux()
	admin.HandleFunc("GET /control/v1/routes", routes.Current)
	admin.HandleFunc("POST /control/v1/routes", routes.Publish)
	admin.HandleFunc("POST /control/v1/routes/{version}/rollback", routes.Rollback)
	admin.HandleFunc("POST /control/v1/purge", purges.Purge)
	admin.HandleFunc("PUT /control/v1/tenants/{id}", tenantHandler.Put)
	admin.HandleFunc("GET /control/v1/cache/stats", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, "{\"entries\":%d,\"bytes\":%d,\"hits\":%d,\"misses\":%d}", store.Stats().Entries, store.Stats().Bytes, store.Stats().Hits, store.Stats().Misses)
	})
	mux.Handle("/control/", platformadapter.Auth(c.AdminToken, admin))
	mux.Handle("/", shield)
	rate := platformadapter.NewRateLimiter(c.RequestsPerSecond)
	handler := platformadapter.WithRequestID(platformadapter.Recover(logger, platformadapter.Timeout(c.RequestTimeout, rate.Middleware(mux))))
	return &Runtime{Config: c, Handler: handler, Shield: shield, Ready: ready, Logger: logger}, nil
}

func DefaultLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
