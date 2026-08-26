package domain

import "testing"

func TestBaseKeyStringAvoidsDelimiterCollision(t *testing.T) {
	a := BaseKey{Tenant: "x", Method: "GET", Host: "a|b", URL: "c", AuthScope: "d"}
	b := BaseKey{Tenant: "x", Method: "GET", Host: "a", URL: "b", AuthScope: "c|d"}
	if a.String() == b.String() {
		t.Fatalf("keys collide: %q", a.String())
	}
}
