package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
)

func TestHealthEndpoint(t *testing.T) {
	t.Parallel()

	db, err := database.Open(config.DatabaseConfig{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "test.db"),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	cfg := config.Default()
	server, err := NewServer(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()

	server.Handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Header().Get("X-Request-ID") == "" {
		t.Fatal("response is missing X-Request-ID")
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("unexpected CORS origin %q", recorder.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestFrontendFallbackDoesNotHandleAPIPaths(t *testing.T) {
	distDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte("<html>app</html>"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	cfg := config.Default()
	cfg.Web.DistDir = distDir
	server, err := NewServer(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	apiRecorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(apiRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil))
	if apiRecorder.Code != http.StatusNotFound || !strings.Contains(apiRecorder.Body.String(), `"code":404`) {
		t.Fatalf("API fallback response = (%d, %q), want JSON 404", apiRecorder.Code, apiRecorder.Body.String())
	}

	pageRecorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(pageRecorder, httptest.NewRequest(http.MethodGet, "/tasks", nil))
	if pageRecorder.Code != http.StatusOK || pageRecorder.Body.String() != "<html>app</html>" {
		t.Fatalf("SPA fallback response = (%d, %q)", pageRecorder.Code, pageRecorder.Body.String())
	}
}
