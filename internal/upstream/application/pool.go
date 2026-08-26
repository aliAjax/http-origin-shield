package application

import (
	"context"
	"fmt"
	"net/url"
	"sync/atomic"

	upstream "github.com/enterprise-labs/http-origin-shield/internal/upstream/domain"
)

type Pool struct {
	endpoints []*upstream.Endpoint
	next      atomic.Uint64
	slots     chan struct{}
}

func NewPool(raw []string, concurrency int) (*Pool, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("at least one upstream required")
	}
	p := &Pool{slots: make(chan struct{}, concurrency)}
	for _, item := range raw {
		u, err := url.Parse(item)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("invalid upstream %q", item)
		}
		p.endpoints = append(p.endpoints, upstream.NewEndpoint(u))
	}
	return p, nil
}
func (p *Pool) Acquire(ctx context.Context) (*upstream.Endpoint, func(), error) {
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	release := func() { <-p.slots }
	start := p.next.Add(1)
	for i := 0; i < len(p.endpoints); i++ {
		e := p.endpoints[(int(start)+i)%len(p.endpoints)]
		if e.Healthy() {
			return e, release, nil
		}
	}
	release()
	return nil, nil, fmt.Errorf("all upstreams unhealthy")
}
func (p *Pool) Healthy() bool {
	for _, e := range p.endpoints {
		if e.Healthy() {
			return true
		}
	}
	return false
}
