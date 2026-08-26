package application

import (
	"testing"
	"time"
)

func TestParseCacheControl(t *testing.T) {
	d, err := ParseCacheControl([]string{"public, s-maxage=20, stale-while-revalidate=5, stale-if-error=60"})
	if err != nil {
		t.Fatal(err)
	}
	if d.SharedMaxAge == nil || *d.SharedMaxAge != 20*time.Second {
		t.Fatalf("unexpected shared max age: %#v", d)
	}
	if d.StaleWhileRevalidate != 5*time.Second || d.StaleIfError != 60*time.Second {
		t.Fatalf("unexpected stale windows: %#v", d)
	}
}
func TestParseSingleRange(t *testing.T) {
	got, err := ParseSingleRange("bytes=10-19", 100)
	if err != nil {
		t.Fatal(err)
	}
	if got.Start != 10 || got.End != 19 {
		t.Fatalf("unexpected range %#v", got)
	}
	suffix, err := ParseSingleRange("bytes=-5", 100)
	if err != nil {
		t.Fatal(err)
	}
	if suffix.Start != 95 || suffix.End != 99 {
		t.Fatalf("unexpected suffix %#v", suffix)
	}
}
