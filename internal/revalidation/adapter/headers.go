package adapter

import (
	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
	"net/http"
)

func Conditional(entry storage.Entry) http.Header {
	return entry.Header
}
func Merge304(entry storage.Entry, headers http.Header) storage.Entry {
	for _, name := range []string{"Date", "Cache-Control", "Expires", "ETag", "Last-Modified", "Vary"} {
		if values, ok := headers[name]; ok {
			entry.Header.Del(name)
			for _, value := range values {
				entry.Header.Add(name, value)
			}
		}
	}
	return entry
}
