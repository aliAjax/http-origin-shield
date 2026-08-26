package application

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestClientForcesRevalidationBypassesFreshHit(t *testing.T) {
	originCalls := 0
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originCalls++
		w.Header().Set("Cache-Control", "public, max-age=60")
		_, _ = io.WriteString(w, "fresh")
	}))
	defer origin.Close()
	cfg := DefaultConfig()
	cfg.DefaultOrigin = origin.URL
	cfg.DiskPath = filepath.Join(t.TempDir(), "cache")
	runtime, err := BuildRuntime(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodGet, "/resource", nil)
	firstReq.Host = "shield"
	runtime.Handler.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK || first.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("warm response code=%d cache=%s", first.Code, first.Header().Get("X-Cache"))
	}
	second := httptest.NewRecorder()
	secondReq := httptest.NewRequest(http.MethodGet, "/resource", nil)
	secondReq.Host = "shield"
	secondReq.Header.Set("Cache-Control", "no-cache")
	runtime.Handler.ServeHTTP(second, secondReq)
	if originCalls != 2 || second.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("client revalidation should bypass fresh hit: originCalls=%d cache=%s", originCalls, second.Header().Get("X-Cache"))
	}
}

func TestNotModifiedRemovesBodyHeaders(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Content-Length", "5")
		_, _ = io.WriteString(w, "hello")
	}))
	defer origin.Close()
	cfg := DefaultConfig()
	cfg.DefaultOrigin = origin.URL
	cfg.DiskPath = filepath.Join(t.TempDir(), "cache")
	runtime, err := BuildRuntime(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodGet, "/resource", nil)
	firstReq.Host = "shield"
	runtime.Handler.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK {
		t.Fatalf("warm response code=%d", first.Code)
	}
	second := httptest.NewRecorder()
	secondReq := httptest.NewRequest(http.MethodGet, "/resource", nil)
	secondReq.Host = "shield"
	secondReq.Header.Set("If-None-Match", `"v1"`)
	runtime.Handler.ServeHTTP(second, secondReq)
	if second.Code != http.StatusNotModified || second.Header().Get("Content-Length") != "" {
		t.Fatalf("304 response should drop body headers: code=%d content-length=%q", second.Code, second.Header().Get("Content-Length"))
	}
}
