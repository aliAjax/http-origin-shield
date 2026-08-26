package domain

import "time"

type CacheDirectives struct {
	NoStore              bool
	NoCache              bool
	Private              bool
	Public               bool
	MustRevalidate       bool
	Immutable            bool
	MaxAge               *time.Duration
	SharedMaxAge         *time.Duration
	StaleWhileRevalidate time.Duration
	StaleIfError         time.Duration
}

type ByteRange struct {
	Start int64
	End   int64
}

func (r ByteRange) Length() int64 { return r.End - r.Start + 1 }
