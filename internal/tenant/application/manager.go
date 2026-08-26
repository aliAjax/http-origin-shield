package application

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	tenant "github.com/enterprise-labs/http-origin-shield/internal/tenant/domain"
)

type Manager struct {
	mu     sync.RWMutex
	header string
	items  map[string]tenant.Tenant
}

func NewManager(header string, bytes int64) *Manager {
	return &Manager{header: header, items: map[string]tenant.Tenant{"default": {ID: "default", MaxEntries: 10000, MaxBytes: bytes, Enabled: true}}}
}
func (m *Manager) Resolve(_ context.Context, r *http.Request) (tenant.Tenant, error) {
	id := r.Header.Get(m.header)
	if id == "" {
		id = "default"
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.items[id]
	if !ok || !t.Enabled {
		return tenant.Tenant{}, fmt.Errorf("tenant %q unavailable", id)
	}
	return t, nil
}
func (m *Manager) Put(ctx context.Context, t tenant.Tenant) error {
	if err := t.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[t.ID] = t
	return nil
}
