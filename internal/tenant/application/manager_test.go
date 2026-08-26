package application

import (
	"context"
	"net/http"
	"testing"

	tenant "github.com/enterprise-labs/http-origin-shield/internal/tenant/domain"
)

func TestManagerResolveDoesNotReuseCancelledContext(t *testing.T) {
	m := NewManager("X-Tenant-ID", 1024)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := m.Resolve(ctx, &http.Request{Header: http.Header{}})
	if err == nil {
		t.Fatal("expected cancelled context error")
	}
}

func TestManagerPutRejectsCancelledContext(t *testing.T) {
	m := NewManager("X-Tenant-ID", 1024)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := m.Put(ctx, tenant.Tenant{ID: "a", MaxEntries: 1, MaxBytes: 1})
	if err == nil {
		t.Fatal("expected cancelled context error")
	}
}
