package adapter

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	codec "github.com/enterprise-labs/http-origin-shield/internal/httpcodec/adapter"
)

type Resolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}
type Transport struct {
	Client   *http.Client
	Resolver Resolver
}

func NewTransport(timeout time.Duration) *Transport {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: dialer.DialContext, MaxIdleConns: 128, MaxIdleConnsPerHost: 32, IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: timeout, ExpectContinueTimeout: time.Second, DisableCompression: true}
	return &Transport{Client: &http.Client{Transport: tr, Timeout: timeout}, Resolver: net.DefaultResolver}
}
func (t *Transport) Do(ctx context.Context, origin *url.URL, in *http.Request, conditional http.Header) (*http.Response, error) {
	target := *origin
	target.Path = joinPath(origin.Path, in.URL.Path)
	target.RawQuery = in.URL.RawQuery
	req, err := http.NewRequestWithContext(ctx, in.Method, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build upstream request: %w", err)
	}
	codec.CopyEndToEnd(req.Header, in.Header)
	req.Header.Del("Authorization")
	req.Header.Del("Cookie")
	req.Header.Del("Range")
	for name, values := range conditional {
		req.Header.Del(name)
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	req.Host = origin.Host
	req.Header.Set("X-Forwarded-Host", in.Host)
	req.Header.Set("X-Forwarded-Proto", "http")
	resp, err := t.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("origin request: %w", err)
	}
	return resp, nil
}
func joinPath(a, b string) string {
	aslash := len(a) > 0 && a[len(a)-1] == '/'
	bslash := len(b) > 0 && b[0] == '/'
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	default:
		return a + b
	}
}
