package application

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestStaleIfErrorOnOrigin5xx(t *testing.T) {
	failing := false
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing {
			http.Error(w, "failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=0, stale-if-error=60")
		w.Header().Set("ETag", `"v1"`)
		_, _ = io.WriteString(w, "usable")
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
	firstRequest := httptest.NewRequest(http.MethodGet, "/resource", nil)
	firstRequest.Host = "shield"
	runtime.Handler.ServeHTTP(first, firstRequest)
	if first.Code != http.StatusOK || first.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("warm response: code=%d cache=%s body=%s", first.Code, first.Header().Get("X-Cache"), first.Body.String())
	}
	failing = true
	time.Sleep(5 * time.Millisecond)
	second := httptest.NewRecorder()
	secondRequest := httptest.NewRequest(http.MethodGet, "/resource", nil)
	secondRequest.Host = "shield"
	runtime.Handler.ServeHTTP(second, secondRequest)
	if second.Code != http.StatusOK || second.Header().Get("X-Cache") != "STALE-IF-ERROR" {
		t.Fatalf("stale response: code=%d cache=%s body=%s", second.Code, second.Header().Get("X-Cache"), second.Body.String())
	}
}

func TestColdHeadPopulatesCompleteGetRepresentation(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		_, _ = io.WriteString(w, "complete-body")
	}))
	defer origin.Close()
	cfg := DefaultConfig()
	cfg.DefaultOrigin = origin.URL
	cfg.DiskPath = filepath.Join(t.TempDir(), "cache")
	runtime, err := BuildRuntime(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	head := httptest.NewRequest(http.MethodHead, "/resource", nil)
	head.Host = "shield"
	headResponse := httptest.NewRecorder()
	runtime.Handler.ServeHTTP(headResponse, head)
	if headResponse.Code != http.StatusOK || headResponse.Body.Len() != 0 {
		t.Fatalf("HEAD response code=%d body=%q", headResponse.Code, headResponse.Body.String())
	}
	get := httptest.NewRequest(http.MethodGet, "/resource", nil)
	get.Host = "shield"
	getResponse := httptest.NewRecorder()
	runtime.Handler.ServeHTTP(getResponse, get)
	if getResponse.Header().Get("X-Cache") != "HIT" || getResponse.Body.String() != "complete-body" {
		t.Fatalf("GET after HEAD cache=%s body=%q", getResponse.Header().Get("X-Cache"), getResponse.Body.String())
	}
}
