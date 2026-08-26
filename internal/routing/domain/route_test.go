package domain

import (
	"errors"
	"testing"
)

func TestRouteValidatePreservesUnderlyingError(t *testing.T) {
	r := Route{ID: "bad", PathPrefix: "/", Origin: "://bad"}
	err := r.Validate()
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput chain, got %v", err)
	}
}
