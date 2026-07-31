package logging

import (
	"context"
	"log/slog"
	"testing"
)

func TestNewUsesConfiguredLevelAndSafeFallback(t *testing.T) {
	if !New("debug").Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("debug logger does not enable debug messages")
	}
	if New("invalid").Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("invalid logger level enables debug messages")
	}
}
