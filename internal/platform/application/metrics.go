package application

import (
	"fmt"
	"io"
	"sync/atomic"
)

type Metrics struct {
	Requests       atomic.Uint64
	Hits           atomic.Uint64
	Misses         atomic.Uint64
	Stale          atomic.Uint64
	Bypass         atomic.Uint64
	OriginRequests atomic.Uint64
	OriginErrors   atomic.Uint64
	Coalesced      atomic.Uint64
	BytesServed    atomic.Uint64
	Purges         atomic.Uint64
}

func (m *Metrics) WritePrometheus(w io.Writer) {
	values := []struct {
		name  string
		help  string
		value uint64
	}{
		{"origin_shield_requests_total", "All proxy requests", m.Requests.Load()},
		{"origin_shield_cache_hits_total", "Fresh cache hits", m.Hits.Load()},
		{"origin_shield_cache_misses_total", "Cache misses", m.Misses.Load()},
		{"origin_shield_cache_stale_total", "Stale responses served", m.Stale.Load()},
		{"origin_shield_cache_bypass_total", "Requests bypassing cache", m.Bypass.Load()},
		{"origin_shield_origin_requests_total", "Requests sent to origin", m.OriginRequests.Load()},
		{"origin_shield_origin_errors_total", "Failed origin requests", m.OriginErrors.Load()},
		{"origin_shield_coalesced_total", "Requests joined to an in-flight fetch", m.Coalesced.Load()},
		{"origin_shield_bytes_served_total", "Response body bytes served", m.BytesServed.Load()},
		{"origin_shield_purges_total", "Purge operations", m.Purges.Load()},
	}
	for _, item := range values {
		_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s counter\n%s %d\n", item.name, item.help, item.name, item.name, item.value)
	}
}
