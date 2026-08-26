package application

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	codec "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/domain"
)

func ParseCacheControl(values []string) (codec.CacheDirectives, error) {
	var d codec.CacheDirectives
	for _, joined := range values {
		for _, raw := range strings.Split(joined, ",") {
			part := strings.TrimSpace(raw)
			if part == "" {
				continue
			}
			pair := strings.SplitN(part, "=", 2)
			name := strings.ToLower(strings.TrimSpace(pair[0]))
			value := ""
			if len(pair) == 2 {
				value = strings.Trim(strings.TrimSpace(pair[1]), "\"")
			}
			switch name {
			case "no-store":
				d.NoStore = true
			case "no-cache":
				d.NoCache = true
			case "private":
				d.Private = true
			case "public":
				d.Public = true
			case "must-revalidate", "proxy-revalidate":
				d.MustRevalidate = true
			case "immutable":
				d.Immutable = true
			case "max-age":
				v, e := seconds(value)
				if e != nil {
					return d, fmt.Errorf("max-age: %w", e)
				}
				d.MaxAge = &v
			case "s-maxage":
				v, e := seconds(value)
				if e != nil {
					return d, fmt.Errorf("s-maxage: %w", e)
				}
				d.SharedMaxAge = &v
			case "stale-while-revalidate":
				v, e := seconds(value)
				if e != nil {
					return d, fmt.Errorf("stale-while-revalidate: %w", e)
				}
				d.StaleWhileRevalidate = v
			case "stale-if-error":
				v, e := seconds(value)
				if e != nil {
					return d, fmt.Errorf("stale-if-error: %w", e)
				}
				d.StaleIfError = v
			}
		}
	}
	return d, nil
}

func seconds(value string) (time.Duration, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid seconds %q", value)
	}
	if n > 315360000 {
		n = 315360000
	}
	return time.Duration(n) * time.Second, nil
}

func ParseAge(value string) time.Duration {
	n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

func ParseHTTPDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC1123, value)
	if err != nil {
		t, err = time.Parse(time.RFC1123Z, value)
	}
	return t, err == nil
}
