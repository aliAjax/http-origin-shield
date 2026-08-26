package application

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPoolAcquireReleasesSlotWhenAllUnhealthy(t *testing.T) {
	p, _ := NewPool([]string{"http://example.test"}, 1)
	p.endpoints[0].Failure()
	p.endpoints[0].Failure()
	p.endpoints[0].Failure()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, _, err := p.Acquire(ctx)
	if err == nil || !strings.Contains(err.Error(), "all upstreams unhealthy") {
		t.Fatalf("first acquire should fail with unhealthy error, got %v", err)
	}
	_, _, err = p.Acquire(ctx)
	if err == nil || !strings.Contains(err.Error(), "all upstreams unhealthy") {
		t.Fatalf("slot should be released after unhealthy failure, got %v", err)
	}
}
