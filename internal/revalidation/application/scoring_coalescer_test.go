package application

import (
	"context"
	"testing"
	"time"

	reval "github.com/enterprise-labs/http-origin-shield/internal/revalidation/domain"
)

func TestCoalescerOnJoinDoesNotDeadlock(t *testing.T) {
	c := NewCoalescer()
	done := make(chan struct{})
	c.OnJoin = func() {
		_ = c.Do(context.Background(), "other", func(context.Context) reval.Result { return reval.Result{} })
		close(done)
	}
	c.mu.Lock()
	leader := &call{done: make(chan struct{})}
	c.calls["first"] = leader
	c.mu.Unlock()
	go func() {
		_ = c.Do(context.Background(), "first", func(context.Context) reval.Result { return reval.Result{} })
	}()
	select {
	case <-done:
		close(leader.done)
	case <-time.After(time.Second):
		t.Fatal("OnJoin was called while holding the coalescer lock")
	}
}
