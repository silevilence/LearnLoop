package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"learnloop/internal/course"
	"learnloop/internal/repository"
	"learnloop/internal/service"
)

func registerStudyRoutes(api *gin.RouterGroup, s *service.StudyService, logger *slog.Logger) {
	handle := func(c *gin.Context) {
		var cmd service.StudyCommand
		if c.Request.Method == http.MethodPost {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20)
			if err := c.ShouldBindJSON(&cmd); err != nil || cmd.Action == "" {
				c.JSON(400, response{Code: 4100, Message: "请检查学习内容后重试"})
				return
			}
		}
		v, err := s.Workspace(c.Request.Context(), c.Param("taskID"), cmd)
		if err != nil {
			studyError(c, logger, err)
			return
		}
		success(c, v)
	}
	api.GET("/tasks/:taskID/study", handle)
	api.GET("/study/timers", func(c *gin.Context) {
		items, err := s.Timers(c.Request.Context())
		if err != nil {
			studyError(c, logger, err)
			return
		}
		success(c, items)
	})
	api.GET("/study/today", func(c *gin.Context) {
		items, err := s.Today(c.Request.Context())
		if err != nil {
			studyError(c, logger, err)
			return
		}
		success(c, items)
	})
	api.POST("/tasks/:taskID/study", handle)
	api.POST("/tasks/:taskID/study/draft", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
		var input service.AssistInput
		if err := c.ShouldBindJSON(&input); err != nil {
			studyError(c, logger, service.ErrInvalidInput)
			return
		}
		draft, err := s.Assist(c.Request.Context(), c.Param("taskID"), input)
		if err != nil {
			studyError(c, logger, err)
			return
		}
		success(c, draft)
	})
}
func studyError(c *gin.Context, logger *slog.Logger, err error) {
	var issue course.ContentIssue
	var provider *service.ProviderError
	switch {
	case errors.As(err, &provider):
		logger.ErrorContext(c.Request.Context(), "draft provider failed", "stage", provider.Stage, "status", provider.Status, "request_id", c.Writer.Header().Get("X-Request-ID"))
		c.JSON(502, response{Code: 5101, Message: "AI 暂时未能生成可用草稿，可重试或继续手动编写"})
	case errors.As(err, &issue):
		c.JSON(400, response{Code: 4104, Message: issue.Error()})
	case errors.Is(err, repository.ErrStudyConflict):
		c.JSON(409, response{Code: 4101, Message: "学习记录已变化，请刷新后重试"})
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(400, response{Code: 4102, Message: "请检查所选课程、题目和答案"})
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(404, response{Code: 4103, Message: "学习任务不存在"})
	default:
		logger.ErrorContext(c.Request.Context(), "study request failed", "error", err, "request_id", c.Writer.Header().Get("X-Request-ID"))
		c.JSON(500, response{Code: 5100, Message: "学习记录暂时不可用，请重试"})
	}
}
