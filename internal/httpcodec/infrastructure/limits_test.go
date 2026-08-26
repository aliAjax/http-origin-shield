package infrastructure

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestLimitRequestBodyDetectsOversize(t *testing.T) {
	r := &http.Request{Body: io.NopCloser(strings.NewReader("12345"))}
	LimitRequestBody(r, 3)
	got, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) <= 3 {
		t.Fatalf("oversized body should expose max+1 bytes, got %d", len(got))
	}
}
