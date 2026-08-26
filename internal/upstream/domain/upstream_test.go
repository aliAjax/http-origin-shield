package domain

import (
	"net/url"
	"testing"
)

func TestEndpointFailureThreshold(t *testing.T) {
	u, _ := url.Parse("http://example.test")
	e := NewEndpoint(u)
	e.Failure()
	if !e.Healthy() {
		t.Fatal("endpoint should remain healthy after one failure")
	}
	e.Failure()
	e.Failure()
	if e.Healthy() {
		t.Fatal("endpoint should become unhealthy after three failures")
	}
}
