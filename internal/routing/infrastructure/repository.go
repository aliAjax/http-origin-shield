package infrastructure

import (
	"context"
	"fmt"
	"sync"

	routing "github.com/enterprise-labs/http-origin-shield/internal/routing/domain"
)

// Repository mirrors published route metadata; PostgreSQL can replace it.
type Repository struct {
	mu     sync.RWMutex
	values map[int64]routing.Version
}

func NewRepository() *Repository { return &Repository{values: make(map[int64]routing.Version)} }
func (r *Repository) Save(ctx context.Context, v routing.Version) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("save route version %d: %v", v.Number, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[v.Number] = v
	return nil
}
func (r *Repository) Get(ctx context.Context, n int64) (routing.Version, error) {
	if err := ctx.Err(); err != nil {
		return routing.Version{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.values[n]
	if !ok {
		return routing.Version{}, fmt.Errorf("route version %d: not found", n)
	}
	return v, nil
}
