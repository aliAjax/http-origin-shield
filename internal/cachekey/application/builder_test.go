package application

import (
	"net/http/httptest"
	"testing"
)

func TestNormalizedAndVaryKeys(t *testing.T) {
	b := Builder{MaxVary: 4}
	r := httptest.NewRequest("GET", "http://example.test/a%2Fb?z=2&a=3&a=1", nil)
	base, ok, err := b.Base(r, "tenant-a", false)
	if err != nil || !ok {
		t.Fatalf("base: %v %v", ok, err)
	}
	if base.URL != "/a/b?a=1&a=3&z=2" {
		t.Fatalf("unexpected normalized url %q", base.URL)
	}
	fields, err := b.ParseVary("Accept-Language, Accept-Encoding")
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Accept-Language", "en")
	first := b.Variant(base, fields, r.Header)
	r.Header.Set("Accept-Language", "ja")
	second := b.Variant(base, fields, r.Header)
	if first == second {
		t.Fatal("vary values must isolate variants")
	}
}
