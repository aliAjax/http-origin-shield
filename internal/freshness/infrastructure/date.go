package infrastructure

import (
	"net/http"
	"time"
)

func EnsureDate(h http.Header, now time.Time) {
	if h.Get("Date") == "" {
		h.Set("Date", now.UTC().Format(http.TimeFormat))
	}
}
