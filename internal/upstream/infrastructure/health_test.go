package infrastructure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestProbeCheckRejects4xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()
	base, _ := url.Parse(srv.URL)
	p := Probe{Client: srv.Client(), Path: "/"}
	if p.Check(context.Background(), base) {
		t.Fatal("4xx response must not be treated as healthy")
	}
}

func TestProbeCheckDefaultsNilClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	base, _ := url.Parse(srv.URL)
	p := Probe{Path: "/"}
	if !p.Check(context.Background(), base) {
		t.Fatal("probe with nil client should use a default client")
	}
}
