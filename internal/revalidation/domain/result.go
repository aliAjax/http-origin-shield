package domain

import storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"

type Result struct {
	Entry       storage.Entry
	CacheStatus string
	Err         error
}
