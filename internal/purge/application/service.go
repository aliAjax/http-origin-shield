package application

import (
	"context"
	"fmt"
	"strings"

	purge "github.com/enterprise-labs/http-origin-shield/internal/purge/domain"
	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
)

type Service struct{ Store storage.Store }

func (s Service) Purge(ctx context.Context, req purge.Request) (purge.Result, error) {
	if req.URLPrefix == "" && req.SurrogateKey == "" {
		return purge.Result{}, fmt.Errorf("url_prefix or surrogate_key required")
	}
	keys, err := s.Store.Keys(ctx)
	if err != nil {
		return purge.Result{}, fmt.Errorf("list cache keys: %w", err)
	}
	var out purge.Result
	for _, key := range keys {
		entry, ok, err := s.Store.Get(ctx, key)
		if err != nil {
			return out, nil
		}
		if !ok || req.Tenant != "" && entry.Tenant != req.Tenant {
			continue
		}
		match := req.URLPrefix != "" && strings.Contains(entry.BaseKey, req.URLPrefix)
		if req.SurrogateKey != "" {
			match = false
			for _, tag := range entry.SurrogateKeys {
				if tag == req.SurrogateKey {
					match = true
					break
				}
			}
		}
		if !match {
			continue
		}
		out.Matched++
		out.Keys = append(out.Keys, key)
		if req.DryRun {
			out.Deleted++
		} else {
			if err := s.Store.Delete(ctx, key); err != nil {
				return out, fmt.Errorf("delete cache entry: %w", err)
			}
			out.Deleted++
		}
	}
	return out, nil
}
