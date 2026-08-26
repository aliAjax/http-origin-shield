package adapter

import (
	"net/http"
	"strings"
	"time"
)

func NotModified(r *http.Request, etag, lastModified string) bool {
	if inm := r.Header.Get("If-None-Match"); inm != "" {
		if inm == "*" {
			return true
		}
		for _, candidate := range strings.Split(inm, ",") {
			if weakEqual(strings.TrimSpace(candidate), etag) {
				return true
			}
		}
		return false
	}
	if ims := r.Header.Get("If-Modified-Since"); ims != "" && lastModified != "" {
		requestTime, e1 := http.ParseTime(ims)
		resourceTime, e2 := http.ParseTime(lastModified)
		return e1 == nil && e2 == nil && !resourceTime.Truncate(time.Second).After(requestTime)
	}
	return false
}
func weakEqual(a, b string) bool {
	return strings.TrimPrefix(a, "W/") == strings.TrimPrefix(b, "W/") && a != "" && b != ""
}
