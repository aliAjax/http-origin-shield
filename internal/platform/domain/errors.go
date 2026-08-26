package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrInvalidInput  = errors.New("invalid input")
	ErrUnavailable   = errors.New("unavailable")
	ErrQuotaExceeded = errors.New("quota exceeded")
)

// Problem preserves a stable machine code while retaining the causal error.
type Problem struct {
	Code    string
	Message string
	Cause   error
}

func (p *Problem) Error() string {
	if p.Cause == nil {
		return p.Code + ": " + p.Message
	}
	return fmt.Sprintf("%s: %s: %v", p.Code, p.Message, p.Cause)
}

func (p *Problem) Unwrap() error { return p.Cause }

func NewProblem(code, message string, cause error) error {
	return &Problem{Code: code, Message: message, Cause: cause}
}
