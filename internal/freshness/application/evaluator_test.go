package application

import (
	"net/http"
	"strings"
	"testing"
	"time"

	fresh "github.com/enterprise-labs/http-origin-shield/internal/freshness/domain"
)

func TestEvaluateMustRevalidateSkipsStaleIfError(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	meta := fresh.Metadata{
		StoredAt:       now.Add(-2 * time.Second),
		FreshFor:       0,
		StaleIfError:   time.Hour,
		MustRevalidate: true,
	}
	e := Evaluator{Now: func() time.Time { return now }}
	if got := e.Evaluate(meta); got.State != fresh.Expired {
		t.Fatalf("must-revalidate expired entry should be expired, got %s", got.State)
	}
}

func TestFromResponseWrapsCacheControlError(t *testing.T) {
	h := make(http.Header)
	h.Set("Cache-Control", "max-age=-1")
	e := Evaluator{DefaultTTL: time.Second}
	if _, err := e.FromResponse(h, time.Now(), time.Now()); err == nil || !strings.Contains(err.Error(), "parse cache-control") {
		t.Fatalf("FromResponse should wrap cache-control errors, got %v", err)
	}
}
