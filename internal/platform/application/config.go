package application

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ListenAddr         string
	AdminToken         string
	DefaultOrigin      string
	DiskPath           string
	MemoryBytes        int64
	DiskBytes          int64
	MaxObjectBytes     int64
	MaxBodyBytes       int64
	OriginConcurrency  int
	RequestTimeout     time.Duration
	OriginTimeout      time.Duration
	ShutdownTimeout    time.Duration
	DefaultTTL         time.Duration
	MaxVaryFields      int
	RequestsPerSecond  int
	TenantHeader       string
	AllowAuthorization bool
}

func DefaultConfig() Config {
	return Config{
		ListenAddr: ":18332", DefaultOrigin: "http://127.0.0.1:19332",
		DiskPath: "./data/cache", MemoryBytes: 32 << 20, DiskBytes: 256 << 20,
		MaxObjectBytes: 16 << 20, MaxBodyBytes: 1 << 20, OriginConcurrency: 32,
		RequestTimeout: 30 * time.Second, OriginTimeout: 15 * time.Second,
		ShutdownTimeout: 10 * time.Second, DefaultTTL: 30 * time.Second,
		MaxVaryFields: 8, RequestsPerSecond: 200, TenantHeader: "X-Tenant-ID",
	}
}

// LoadConfig reads the small YAML subset used by the shipped config,
// then overlays ORIGIN_SHIELD_* environment variables.
func LoadConfig(path string) (Config, error) {
	c := DefaultConfig()
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return c, fmt.Errorf("open config: %w", err)
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(strings.SplitN(s.Text(), "#", 2)[0])
			if line == "" || !strings.Contains(line, ":") {
				continue
			}
			parts := strings.SplitN(line, ":", 2)
			if err := applyConfig(&c, strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), "\"'")); err != nil {
				return c, fmt.Errorf("config line %q: %w", line, err)
			}
		}
		if err := s.Err(); err != nil {
			return c, fmt.Errorf("scan config: %w", err)
		}
	}
	for _, item := range []struct{ env, key string }{
		{"ORIGIN_SHIELD_LISTEN_ADDR", "listen_addr"}, {"ORIGIN_SHIELD_ADMIN_TOKEN", "admin_token"},
		{"ORIGIN_SHIELD_DEFAULT_ORIGIN", "default_origin"}, {"ORIGIN_SHIELD_DISK_PATH", "disk_path"},
		{"ORIGIN_SHIELD_MEMORY_BYTES", "memory_bytes"}, {"ORIGIN_SHIELD_DISK_BYTES", "disk_bytes"},
		{"ORIGIN_SHIELD_MAX_OBJECT_BYTES", "max_object_bytes"}, {"ORIGIN_SHIELD_ORIGIN_CONCURRENCY", "origin_concurrency"},
		{"ORIGIN_SHIELD_REQUEST_TIMEOUT", "request_timeout"}, {"ORIGIN_SHIELD_ORIGIN_TIMEOUT", "origin_timeout"},
		{"ORIGIN_SHIELD_DEFAULT_TTL", "default_ttl"}, {"ORIGIN_SHIELD_TENANT_HEADER", "tenant_header"},
	} {
		if value, ok := os.LookupEnv(item.env); ok {
			if err := applyConfig(&c, item.key, value); err != nil {
				return c, fmt.Errorf("%s: %w", item.env, err)
			}
		}
	}
	return c, nil
}

func applyConfig(c *Config, key, value string) error {
	parseInt := func(dst *int) error {
		v, e := strconv.Atoi(value)
		if e == nil {
			*dst = v
		}
		return e
	}
	parseInt64 := func(dst *int64) error {
		v, e := strconv.ParseInt(value, 10, 64)
		if e == nil {
			*dst = v
		}
		return e
	}
	parseDuration := func(dst *time.Duration) error {
		v, e := time.ParseDuration(value)
		if e == nil {
			*dst = v
		}
		return e
	}
	switch key {
	case "listen_addr":
		c.ListenAddr = value
	case "admin_token":
		c.AdminToken = value
	case "default_origin":
		c.DefaultOrigin = value
	case "disk_path":
		c.DiskPath = value
	case "memory_bytes":
		return parseInt64(&c.MemoryBytes)
	case "disk_bytes":
		return parseInt64(&c.DiskBytes)
	case "max_object_bytes":
		return parseInt64(&c.MaxObjectBytes)
	case "max_body_bytes":
		return parseInt64(&c.MaxBodyBytes)
	case "origin_concurrency":
		return parseInt(&c.OriginConcurrency)
	case "request_timeout":
		return parseDuration(&c.RequestTimeout)
	case "origin_timeout":
		return parseDuration(&c.OriginTimeout)
	case "shutdown_timeout":
		return parseDuration(&c.ShutdownTimeout)
	case "default_ttl":
		return parseDuration(&c.DefaultTTL)
	case "max_vary_fields":
		return parseInt(&c.MaxVaryFields)
	case "requests_per_second":
		return parseInt(&c.RequestsPerSecond)
	case "tenant_header":
		c.TenantHeader = value
	case "allow_authorization":
		v, e := strconv.ParseBool(value)
		if e != nil {
			return e
		}
		c.AllowAuthorization = v
	default:
		return nil
	}
	return nil
}

func (c Config) Validate() error {
	if c.ListenAddr == "" || c.DefaultOrigin == "" {
		return fmt.Errorf("listen_addr and default_origin are required")
	}
	if c.MemoryBytes <= 0 || c.DiskBytes < c.MemoryBytes {
		return fmt.Errorf("invalid storage limits")
	}
	if c.MaxObjectBytes <= 0 || c.OriginConcurrency <= 0 {
		return fmt.Errorf("invalid origin limits")
	}
	return nil
}
