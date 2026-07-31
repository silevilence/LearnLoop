package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"learnloop/internal/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var ErrServerClosed = http.ErrServerClosed

func NewServer(cfg config.Config, db *gorm.DB, logger *slog.Logger) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), requestID(), requestLogger(logger), cors(cfg.Server.CORSOrigins))

	api := router.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			c.JSON(http.StatusServiceUnavailable, response{Code: 1001, Message: "database unavailable", Data: nil})
			return
		}
		success(c, gin.H{"status": "healthy"})
	})

	serveFrontend(router, cfg.Web.DistDir)
	return &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port), Handler: router}
}

func serveFrontend(router *gin.Engine, distDir string) {
	index := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		return
	}
	router.StaticFS("/assets", http.Dir(filepath.Join(distDir, "assets")))
	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && c.Request.URL.Path != "/api" {
			c.File(index)
			return
		}
		c.JSON(http.StatusNotFound, response{Code: 404, Message: "not found", Data: nil})
	})
}

func Shutdown(server *http.Server, ctx context.Context) error {
	if err := server.Shutdown(ctx); err != nil && !errors.Is(err, ErrServerClosed) {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	return nil
}
