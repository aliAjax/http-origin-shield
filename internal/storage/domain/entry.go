package domain

import (
	"context"
	"net/http"
	"time"

	fresh "github.com/enterprise-labs/http-origin-shield/internal/freshness/domain"
)

type Entry struct {
	Key           string         `json:"key"`
	BaseKey       string         `json:"base_key"`
	Tenant        string         `json:"tenant"`
	Status        int            `json:"status"`
	Header        http.Header    `json:"header"`
	Body          []byte         `json:"-"`
	Vary          []string       `json:"vary"`
	SurrogateKeys []string       `json:"surrogate_keys"`
	Freshness     fresh.Metadata `json:"freshness"`
	StoredAt      time.Time      `json:"stored_at"`
	Checksum      string         `json:"checksum"`
}

func (e Entry) Clone() Entry {
	out := e
	out.Header = e.Header.Clone()
	out.Body = append([]byte(nil), e.Body...)
	out.Vary = append([]string(nil), e.Vary...)
	out.SurrogateKeys = append([]string(nil), e.SurrogateKeys...)
	return out
}
func (e Entry) Size() int64 {
	n := int64(len(e.Body) + len(e.Key) + len(e.BaseKey))
	for k, values := range e.Header {
		n += int64(len(k))
		for _, v := range values {
			n += int64(len(v))
		}
	}
	return n
}

type Store interface {
	Get(context.Context, string) (Entry, bool, error)
	Put(context.Context, Entry) error
	Delete(context.Context, string) error
	Keys(context.Context) ([]string, error)
	Stats() Stats
}

type Stats struct {
	Entries     int    `json:"entries"`
	Bytes       int64  `json:"bytes"`
	Hits        uint64 `json:"hits"`
	Misses      uint64 `json:"misses"`
	Evictions   uint64 `json:"evictions"`
	Corruptions uint64 `json:"corruptions"`
}
