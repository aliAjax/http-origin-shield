package infrastructure

import (
	"math"
	"time"
)

func Delay(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 8 {
		attempt = 8
	}
	return time.Duration(math.Pow(2, float64(attempt))) * 100 * time.Millisecond
}
