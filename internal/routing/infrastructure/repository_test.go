package infrastructure

import (
	"context"
	"errors"
	"testing"

	routing "github.com/enterprise-labs/http-origin-shield/internal/routing/domain"
)

func TestRepositorySaveWrapsContextError(t *testing.T) {
	r := NewRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := r.Save(ctx, routing.Version{Number: 1})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled chain, got %v", err)
	}
}

func TestRepositoryGetWrapsNotFound(t *testing.T) {
	r := NewRepository()
	_, err := r.Get(context.Background(), 99)
	if !errors.Is(err, routing.ErrNotFound) {
		t.Fatalf("expected ErrNotFound chain, got %v", err)
	}
}
