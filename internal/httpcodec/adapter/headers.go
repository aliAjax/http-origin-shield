package adapter

import (
	"fmt"
	"net/http"
	"strings"
	"unicode"
)

var hopByHop = map[string]bool{"Connection": true, "Proxy-Connection": true, "Keep-Alive": true, "Proxy-Authenticate": true, "Proxy-Authorization": true, "Te": true, "Trailer": true, "Transfer-Encoding": true, "Upgrade": true}

func ValidateRequest(r *http.Request) error {
	if r.URL.Scheme != "" || r.URL.Host != "" {
		return fmt.Errorf("absolute-form request target rejected")
	}
	if strings.ContainsAny(r.RequestURI, "\r\n") {
		return fmt.Errorf("request target contains control characters")
	}
	if len(r.Header.Values("Content-Length")) > 1 {
		return fmt.Errorf("multiple content-length fields")
	}
	if r.Header.Get("Transfer-Encoding") != "" && r.Header.Get("Content-Length") != "" {
		return fmt.Errorf("ambiguous request framing")
	}
	for name, values := range r.Header {
		if !validToken(name) {
			return fmt.Errorf("invalid header name")
		}
		for _, value := range values {
			if strings.ContainsAny(value, "\r\n") {
				return fmt.Errorf("invalid %s value", name)
			}
		}
	}
	return nil
}

func validToken(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r > 127 || unicode.IsSpace(r) || strings.ContainsRune("()<>@,;:\"/[]?={}\t", r) {
			return false
		}
	}
	return true
}

func CopyEndToEnd(dst, src http.Header) {
	for name, values := range src {
		canonical := http.CanonicalHeaderKey(name)
		if hopByHop[canonical] {
			continue
		}
		for _, v := range values {
			dst.Add(canonical, v)
		}
	}
}

func StripHopByHop(h http.Header) {
	for name := range hopByHop {
		h.Del(name)
	}
	for _, token := range strings.Split(h.Get("Connection"), ",") {
		h.Del(strings.TrimSpace(token))
	}
	h.Del("Connection")
}
