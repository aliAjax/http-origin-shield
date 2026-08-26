package application

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"

	keydomain "github.com/enterprise-labs/http-origin-shield/internal/cachekey/domain"
)

type Builder struct{ MaxVary int }

func (b Builder) Base(r *http.Request, tenant string, allowAuthorization bool) (keydomain.BaseKey, bool, error) {
	method := r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	if method != http.MethodGet {
		return keydomain.BaseKey{}, false, nil
	}
	auth := "anonymous"
	if value := r.Header.Get("Authorization"); value != "" {
		if !allowAuthorization {
			return keydomain.BaseKey{}, false, nil
		}
		sum := sha256.Sum256([]byte(value))
		auth = hex.EncodeToString(sum[:8])
	}
	host := strings.ToLower(r.Host)
	normalized, err := normalizeURL(r.URL)
	if err != nil {
		return keydomain.BaseKey{}, false, fmt.Errorf("normalize url: %w", err)
	}
	return keydomain.BaseKey{Tenant: tenant, Method: method, Host: host, URL: normalized, AuthScope: auth}, true, nil
}

func normalizeURL(u *url.URL) (string, error) {
	clone := *u
	clone.Fragment = ""
	clone.Scheme = ""
	clone.Host = ""
	path, err := url.PathUnescape(clone.EscapedPath())
	if err != nil {
		return "", err
	}
	if path == "" {
		path = "/"
	}
	clone.Path = path
	clone.RawPath = ""
	q := clone.Query()
	for name := range q {
		values := q[name]
		sort.Strings(values)
		q[name] = values
	}
	clone.RawQuery = q.Encode()
	return clone.RequestURI(), nil
}

func (b Builder) ParseVary(value string) ([]string, error) {
	seen := map[string]bool{}
	var fields []string
	for _, raw := range strings.Split(value, ",") {
		name := http.CanonicalHeaderKey(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if name == "*" {
			return nil, fmt.Errorf("vary star is uncacheable")
		}
		if !seen[name] {
			seen[name] = true
			fields = append(fields, name)
		}
	}
	sort.Strings(fields)
	if len(fields) > b.MaxVary {
		return nil, fmt.Errorf("vary has %d dimensions, limit %d", len(fields), b.MaxVary)
	}
	return fields, nil
}

func (b Builder) Variant(base keydomain.BaseKey, fields []string, h http.Header) keydomain.VariantKey {
	sum := sha256.New()
	for _, field := range fields {
		sum.Write([]byte(strings.ToLower(field)))
		sum.Write([]byte{0})
		for _, value := range h.Values(field) {
			sum.Write([]byte(value))
			sum.Write([]byte{0})
		}
	}
	return keydomain.VariantKey{Base: base.String(), Fingerprint: hex.EncodeToString(sum.Sum(nil)[:12])}
}
