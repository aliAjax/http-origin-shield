package adapter

import (
	"context"
	"testing"
)

func TestDecideRejectsNilObserver(t *testing.T) {
	_, err := Decide(context.Background(), nil, "key", 1)
	if err == nil {
		t.Fatal("nil observer should return an error")
	}
}
