package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"learnloop/internal/config"
	"learnloop/internal/repository"
	"learnloop/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewServer(cfg config.Config, db *gorm.DB, logger *slog.Logger) (*http.Server, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(cfg.Server.TrustedProxies); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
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
	learningRepository := repository.NewLearningRepository(db)
	registerLearningRoutes(api, service.NewLearningService(learningRepository), cfg.StudyEnabled)
	if cfg.StudyEnabled {
		studyService := service.NewStudyService(learningRepository)
		studyService.ConfigureAI(cfg.AI)
		registerStudyRoutes(api, studyService, logger)
	} else {
		api.GET("/study/timers", func(c *gin.Context) { success(c, []service.StudyTimer{}) })
	}
	registerPracticeRoutes(api, service.NewPracticeService(learningRepository, cfg.Storage.UploadDir))

	serveFrontend(router, cfg.Web.DistDir)
	return &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port), Handler: router}, nil
}

func serveFrontend(router *gin.Engine, distDir string) {
	index := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		return
	}
	router.StaticFS("/assets", http.Dir(filepath.Join(distDir, "assets")))
	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && !strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.File(index)
			return
		}
		c.JSON(http.StatusNotFound, response{Code: 404, Message: "not found", Data: nil})
	})
}
