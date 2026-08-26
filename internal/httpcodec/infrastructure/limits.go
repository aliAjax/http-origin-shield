package infrastructure

import (
	"io"
	"net/http"
)

type LimitedBody struct {
	Reader io.Reader
	Closer io.Closer
}

func (b *LimitedBody) Read(p []byte) (int, error) { return b.Reader.Read(p) }
func (b *LimitedBody) Close() error               { return b.Closer.Close() }
func LimitRequestBody(r *http.Request, max int64) {
	if r.Body != nil {
		r.Body = &LimitedBody{Reader: io.LimitReader(r.Body, max+1), Closer: r.Body}
	}
}
