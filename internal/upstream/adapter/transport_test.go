package adapter

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestTransportDoRespectsRequestContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	origin, _ := url.Parse(srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond)
	tr := &Transport{Client: srv.Client()}
	in, _ := http.NewRequest(http.MethodGet, "/", nil)
	_, err := tr.Do(ctx, origin, in, nil)
	if err == nil {
		t.Fatal("transport should propagate a cancelled context")
	}
}

func TestTransportDoSendsForwardedProtoForHTTPS(t *testing.T) {
	origin, _ := url.Parse("https://example.test")
	in, _ := http.NewRequest(http.MethodGet, "/", nil)
	var got string
	roundTrip := func(req *http.Request) (*http.Response, error) {
		got = req.Header.Get("X-Forwarded-Proto")
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	tr := &Transport{Client: &http.Client{Transport: roundTripperFunc(roundTrip)}}
	if _, err := tr.Do(context.Background(), origin, in, nil); err != nil {
		t.Fatal(err)
	}
	if got != "https" {
		t.Fatalf("X-Forwarded-Proto should be https, got %q", got)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
