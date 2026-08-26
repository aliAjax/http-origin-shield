package application

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	routing "github.com/enterprise-labs/http-origin-shield/internal/routing/domain"
)

func TestRouterMatchPreservesNotFoundChain(t *testing.T) {
	r := NewRouter("http://127.0.0.1:8080", 0)
	r.Publish(context.Background(), []routing.Route{{ID: "other", Host: "other.example", PathPrefix: "/", Origin: "http://127.0.0.1:8080", Enabled: true}})
	_, err := r.Match(context.Background(), &http.Request{URL: &url.URL{Path: "/resource"}, Host: "example.com"})
	if !errors.Is(err, routing.ErrNotFound) {
		t.Fatalf("expected ErrNotFound chain, got %v", err)
	}
}
