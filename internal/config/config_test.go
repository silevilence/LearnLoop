package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Database.Driver != "sqlite" {
		t.Fatalf("database driver = %q, want sqlite", cfg.Database.Driver)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("port = %d, want 8080", cfg.Server.Port)
	}
}

func TestLoadRejectsInvalidEnvironmentPort(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configFile, nil, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Setenv("LEARNLOOP_CONFIG_FILE", configFile)
	t.Setenv("LEARNLOOP_SERVER_PORT", "abc")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "parse LEARNLOOP_SERVER_PORT") {
		t.Fatalf("Load() error = %v, want invalid port error", err)
	}
}
