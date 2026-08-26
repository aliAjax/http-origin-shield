package infrastructure

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type Probe struct {
	Client *http.Client
	Path   string
}

func (p Probe) Check(ctx context.Context, base *url.URL) bool {
	target := *base
	target.Path = p.Path
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target.String(), nil)
	if err != nil {
		return false
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500
}
func NewProbe() Probe { return Probe{Client: &http.Client{Timeout: 2 * time.Second}, Path: "/healthz"} }
