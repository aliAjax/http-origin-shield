package application

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	reval "github.com/enterprise-labs/http-origin-shield/internal/revalidation/domain"
)

func TestCoalescerRunsOneFetch(t *testing.T) {
	c := NewCoalescer()
	var calls atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			result := c.Do(context.Background(), "same", func(context.Context) reval.Result {
				calls.Add(1)
				time.Sleep(25 * time.Millisecond)
				return reval.Result{CacheStatus: "MISS"}
			})
			if result.Err != nil {
				t.Error(result.Err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected one fetch, got %d", calls.Load())
	}
}
