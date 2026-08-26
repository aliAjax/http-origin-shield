package infrastructure

import (
	"context"
	purge "github.com/enterprise-labs/http-origin-shield/internal/purge/domain"
	"sync"
	"time"
)

type Event struct {
	At      time.Time
	Actor   string
	Request purge.Request
	Result  purge.Result
}
type Audit struct {
	mu     sync.Mutex
	events []Event
	limit  int
}

func NewAudit(limit int) *Audit { return &Audit{limit: limit} }
func (a *Audit) Append(ctx context.Context, e Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, e)
	if len(a.events) > a.limit {
		a.events = append([]Event(nil), a.events[len(a.events)-a.limit:]...)
	}
	return nil
}
