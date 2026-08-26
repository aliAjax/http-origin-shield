package domain

import "testing"

func TestDefaultPolicyHasPositiveObjectLimit(t *testing.T) {
	p := DefaultPolicy()
	if p.MaximumObjectBytes <= 0 {
		t.Fatalf("expected positive object limit, got %d", p.MaximumObjectBytes)
	}
}
