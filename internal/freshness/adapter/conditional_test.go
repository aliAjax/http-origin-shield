package adapter

import (
	"net/http"
	"testing"
)

func TestNotModifiedRejectsEmptyETag(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "https://example.test/object", nil)
	r.Header.Set("If-None-Match", "*")
	if NotModified(r, "", "Thu, 01 Jan 2026 00:00:00 GMT") {
		t.Fatal("empty ETag must not match If-None-Match: *")
	}
}

func TestNotModifiedWeakMatch(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "https://example.test/object", nil)
	r.Header.Set("If-None-Match", "W/\"abc\"")
	if !NotModified(r, "\"abc\"", "") {
		t.Fatal("weak ETag should be equivalent to strong ETag")
	}
}

func TestWeakEqualTrimsWhitespace(t *testing.T) {
	if !weakEqual(" W/\"abc\" ", "\"abc\"") {
		t.Fatal("weakEqual should trim surrounding whitespace")
	}
}
