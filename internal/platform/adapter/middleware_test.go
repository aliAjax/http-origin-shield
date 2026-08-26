package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithRequestIDPreservesContext(t *testing.T) {
	type parentKey struct{}
	parent := context.WithValue(context.Background(), parentKey{}, "kept")
	seen := ""
	handler := WithRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = r.Context().Value(parentKey{}).(string)
		w.WriteHeader(http.StatusNoContent)
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(parent)
	r.Header.Set("X-Request-ID", "req-123")
	handler.ServeHTTP(httptest.NewRecorder(), r)
	if seen != "kept" {
		t.Fatal("parent context value was lost")
	}
}

func TestAuthTrimsAuthorizationBearer(t *testing.T) {
	handler := Auth("secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer   secret")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("authorization with surrounding whitespace should pass, got %d", w.Code)
	}
}
