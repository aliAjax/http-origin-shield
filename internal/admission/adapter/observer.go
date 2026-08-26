package adapter

import (
	"context"
	admission "github.com/enterprise-labs/http-origin-shield/internal/admission/domain"
)

type Observer interface {
	Observe(string, int64) admission.Decision
}

func Decide(ctx context.Context, o Observer, key string, size int64) (admission.Decision, error) {
	if err := ctx.Err(); err != nil {
		return admission.Decision{}, err
	}
	return o.Observe(key, size), nil
}
