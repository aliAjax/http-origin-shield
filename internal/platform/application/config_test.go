package application

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigReturnsUnknownKeyError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("listen_addr: \":1234\"\nunknown_key: value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("unknown config key should return an error")
	}
}

func TestConfigValidateRejectsInvalidOperationalLimits(t *testing.T) {
	c := DefaultConfig()
	c.RequestTimeout = 0
	if err := c.Validate(); err == nil {
		t.Fatal("non-positive request timeout should be rejected")
	}
	c = DefaultConfig()
	c.MaxVaryFields = 0
	if err := c.Validate(); err == nil {
		t.Fatal("non-positive MaxVaryFields should be rejected")
	}
}
