package domain

import (
	"fmt"
	"regexp"
)

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)

type Tenant struct {
	ID         string `json:"id"`
	MaxEntries int    `json:"max_entries"`
	MaxBytes   int64  `json:"max_bytes"`
	Enabled    bool   `json:"enabled"`
}

func (t Tenant) Validate() error {
	if !validID.MatchString(t.ID) {
		return fmt.Errorf("invalid tenant id")
	}
	if t.MaxEntries <= 0 || t.MaxBytes <= 0 {
		return fmt.Errorf("positive quotas required")
	}
	return nil
}
