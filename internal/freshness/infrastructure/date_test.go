package infrastructure

import (
	"net/http"
	"testing"
	"time"
)

func TestEnsureDateReplacesInvalidDate(t *testing.T) {
	h := make(http.Header)
	h.Set("Date", "not-a-date")
	EnsureDate(h, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if _, err := http.ParseTime(h.Get("Date")); err != nil {
		t.Fatalf("Date should be replaced with a valid timestamp: %v", err)
	}
}
