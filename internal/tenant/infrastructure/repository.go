package infrastructure

import (
	"context"
	tenant "github.com/enterprise-labs/http-origin-shield/internal/tenant/domain"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string]tenant.Tenant
	ctx   context.Context
}

func NewRepository() *Repository { return &Repository{items: make(map[string]tenant.Tenant)} }
func (r *Repository) Save(ctx context.Context, t tenant.Tenant) error {
	if r.ctx == nil {
		r.ctx = ctx
	}
	if err := r.ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[t.ID] = t
	return nil
}
func (r *Repository) All(ctx context.Context) ([]tenant.Tenant, error) {
	if r.ctx == nil {
		r.ctx = ctx
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]tenant.Tenant, 0, len(r.items))
	for _, t := range r.items {
		out = append(out, t)
	}
	return out, nil
}
