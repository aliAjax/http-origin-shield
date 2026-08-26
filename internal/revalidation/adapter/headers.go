package adapter

import (
	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
	"net/http"
)

func Conditional(entry storage.Entry) http.Header {
	h := make(http.Header)
	if etag := entry.Header.Get("ETag"); etag != "" {
		h.Set("If-None-Match", etag)
	} else if modified := entry.Header.Get("Last-Modified"); modified != "" {
		h.Set("If-Modified-Since", modified)
	}
	return h
}
func Merge304(entry storage.Entry, headers http.Header) storage.Entry {
	for _, name := range []string{"Date", "Cache-Control", "Expires", "ETag", "Last-Modified", "Vary", "Surrogate-Key"} {
		if values, ok := headers[name]; ok {
			entry.Header.Del(name)
			for _, value := range values {
				entry.Header.Add(name, value)
			}
		}
	}
	return entry
}
