package domain

import (
	"testing"
	"time"
)

func TestRealClockReturnsUTC(t *testing.T) {
	if got := (RealClock{}).Now().Location(); got != time.UTC {
		t.Fatalf("RealClock should return UTC time, got %v", got)
	}
}
