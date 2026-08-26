package infrastructure

import "testing"

func TestReadinessSetPropagates(t *testing.T) {
	var r Readiness
	r.Set(false)
	if r.Ready() {
		t.Fatal("Readiness.Set(false) should leave readiness false")
	}
	r.Set(true)
	if !r.Ready() {
		t.Fatal("Readiness.Set(true) should set readiness true")
	}
}
