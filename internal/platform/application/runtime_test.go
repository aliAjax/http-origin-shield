package application

import (
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestBuildRuntimeWrapsInvalidConfigError(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ListenAddr = ""
	_, err := BuildRuntime(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err == nil || !strings.Contains(err.Error(), "invalid config") {
		t.Fatalf("BuildRuntime should wrap invalid config error, got %v", err)
	}
}
