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

func TestStudyProviderConfig(t *testing.T) {
	t.Setenv("LEARNLOOP_STUDY_ENABLED", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("accepted invalid feature flag")
	}
	t.Setenv("LEARNLOOP_STUDY_ENABLED", "true")
	t.Setenv("LEARNLOOP_AI_MODEL", "model")
	for endpoint, valid := range map[string]bool{"http://127.0.0.1:1234/chat": true, "https://model.example/chat": true, "https://token:model@host/chat": false, "http://example.org": false, "http://": false} {
		t.Setenv("LEARNLOOP_AI_ENDPOINT", endpoint)
		_, err := Load()
		if (err == nil) != valid {
			t.Errorf("%s: %v", endpoint, err)
		}
	}
}
