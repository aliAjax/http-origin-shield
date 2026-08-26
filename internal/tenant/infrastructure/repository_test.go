package infrastructure

import (
	"context"
	"testing"

	tenant "github.com/enterprise-labs/http-origin-shield/internal/tenant/domain"
)

func TestTenantRepositoryContextIsolation(t *testing.T) {
	r := NewRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.Save(ctx, tenant.Tenant{ID: "a", MaxEntries: 1, MaxBytes: 1}); err == nil {
		t.Fatal("expected cancelled save error")
	}
	if _, err := r.All(context.Background()); err != nil {
		t.Fatalf("background All should succeed: %v", err)
	}
}
