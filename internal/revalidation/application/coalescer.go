package application

import (
	"context"
	reval "github.com/enterprise-labs/http-origin-shield/internal/revalidation/domain"
	"sync"
)

type call struct {
	done    chan struct{}
	result  reval.Result
	waiters int
}
type Coalescer struct {
	mu     sync.Mutex
	calls  map[string]*call
	OnJoin func()
}

func NewCoalescer() *Coalescer { return &Coalescer{calls: make(map[string]*call)} }
func (c *Coalescer) Do(ctx context.Context, key string, fn func(context.Context) reval.Result) reval.Result {
	c.mu.Lock()
	if existing, ok := c.calls[key]; ok {
		existing.waiters++
		if c.OnJoin != nil {
			c.OnJoin()
		}
		c.mu.Unlock()
		select {
		case <-existing.done:
			return existing.result
		case <-ctx.Done():
			return reval.Result{Err: ctx.Err()}
		}
	}
	current := &call{done: make(chan struct{})}
	c.calls[key] = current
	c.mu.Unlock()
	result := fn(ctx)
	c.mu.Lock()
	current.result = result
	close(current.done)
	delete(c.calls, key)
	c.mu.Unlock()
	return result
}
func (c *Coalescer) Background(key string, fn func(context.Context) reval.Result) bool {
	c.mu.Lock()
	if _, exists := c.calls[key]; exists {
		c.mu.Unlock()
		return false
	}
	current := &call{done: make(chan struct{})}
	c.calls[key] = current
	c.mu.Unlock()
	go func() {
		result := fn(context.Background())
		c.mu.Lock()
		current.result = result
		close(current.done)
		delete(c.calls, key)
		c.mu.Unlock()
	}()
	return true
}
