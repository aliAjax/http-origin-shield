package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var (
	ErrNotFound      = errors.New("route not found")
	ErrInvalidInput  = errors.New("invalid input")
)

type Route struct {
	ID          string        `json:"id"`
	Host        string        `json:"host"`
	PathPrefix  string        `json:"path_prefix"`
	Origin      string        `json:"origin"`
	DefaultTTL  time.Duration `json:"default_ttl"`
	Enabled     bool          `json:"enabled"`
	StripPrefix bool          `json:"strip_prefix"`
}

func (r Route) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("route id required")
	}
	if r.PathPrefix == "" || !strings.HasPrefix(r.PathPrefix, "/") {
		return fmt.Errorf("path prefix must start with /")
	}
	u, err := url.Parse(r.Origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("valid http origin required")
	}
	return nil
}

type Version struct {
	Number    int64     `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	Routes    []Route   `json:"routes"`
}

func (v Version) Validate() error {
	if len(v.Routes) == 0 {
		return fmt.Errorf("at least one route required")
	}
	ids := map[string]bool{}
	for _, route := range v.Routes {
		if err := route.Validate(); err != nil {
			return fmt.Errorf("route %s: %v", route.ID, err)
		}
		if ids[route.ID] {
			return fmt.Errorf("duplicate route id %s", route.ID)
		}
		ids[route.ID] = true
	}
	return nil
}
