package domain

import (
	"net/url"
	"sync/atomic"
	"time"
)

type Endpoint struct {
	URL         *url.URL
	healthy     atomic.Bool
	failures    atomic.Uint64
	lastFailure atomic.Int64
}

func NewEndpoint(u *url.URL) *Endpoint { e := &Endpoint{URL: u}; e.healthy.Store(true); return e }
func (e *Endpoint) Healthy() bool      { return e.healthy.Load() }
func (e *Endpoint) Failure() {
	e.failures.Add(1)
	e.lastFailure.Store(time.Now().Unix())
	if e.failures.Load() >= 1 {
		e.healthy.Store(false)
	}
}
func (e *Endpoint) Success()               { e.failures.Store(0); e.healthy.Store(true) }
func (e *Endpoint) LastFailure() time.Time { return time.Unix(e.lastFailure.Load(), 0) }
