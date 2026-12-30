package httpapi

import (
	"errors"
	"net/http"

	"learnloop/internal/model"
	"learnloop/internal/service"

	"github.com/gin-gonic/gin"
)

type learningHandler struct {
	service      *service.LearningService
	studyEnabled bool
}

func registerLearningRoutes(api *gin.RouterGroup, learningService *service.LearningService, enabled bool) {
	handler := &learningHandler{service: learningService, studyEnabled: enabled}
	api.GET("/tasks", handler.listTasks)
	api.GET("/task-templates", func(c *gin.Context) {
		templates := []string{}
		if enabled {
			templates = append(templates, "analyst")
		}
		success(c, templates)
	})
	api.POST("/tasks", handler.createTask)
	api.PATCH("/tasks/:taskID", handler.updateTask)
	api.DELETE("/tasks/:taskID", handler.deleteTask)
	api.POST("/tasks/check-ins", handler.checkInTasks)
	api.GET("/tasks/:taskID/materials", handler.listMaterials)
	api.POST("/tasks/:taskID/materials", handler.createMaterial)
	api.PATCH("/materials/:materialID", handler.updateMaterial)
	api.DELETE("/materials/:materialID", handler.deleteMaterial)
	api.GET("/materials/:materialID/notes", handler.listNotes)
	api.POST("/materials/:materialID/notes", handler.createNote)
	api.PATCH("/notes/:noteID", handler.updateNote)
	api.DELETE("/notes/:noteID", handler.deleteNote)
}

type taskRequest struct {
	Template    string `json:"template"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type materialLinkRequest struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type materialRequest struct {
	Title string                `json:"title"`
	Type  string                `json:"type"`
	Links []materialLinkRequest `json:"links"`
}

type noteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type checkInRequest struct {
	TaskIDs []string `json:"taskIds"`
}

type taskResponse struct {
	model.StudyTask
	StudyEnabled   bool `json:"studyEnabled"`
	CheckedInToday bool `json:"checkedInToday"`
}

type materialResponse struct {
	model.Material
	Links []model.MaterialLink `json:"links"`
}

func (h *learningHandler) listTasks(c *gin.Context) {
	tasks, err := h.service.ListTasks(c.Request.Context())
	if err != nil {
		writeLearningError(c, err)
		return
	}
	data := make([]taskResponse, 0, len(tasks))
	for _, task := range tasks {
		data = append(data, taskResponse{StudyTask: task.Task, CheckedInToday: task.CheckedInToday, StudyEnabled: h.studyEnabled})
	}
	success(c, data)
}

func (h *learningHandler) createTask(c *gin.Context) {
	var request taskRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	if request.Template != "" && !h.studyEnabled {
		writeLearningError(c, service.ErrInvalidInput)
		return
	}
	input := toTaskInput(request)
	input.Template = request.Template
	task, err := h.service.CreateTask(c.Request.Context(), input)
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response{Code: 0, Message: "ok", Data: task})
}

func (h *learningHandler) updateTask(c *gin.Context) {
	var request taskRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	task, err := h.service.UpdateTask(c.Request.Context(), c.Param("taskID"), toTaskInput(request))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, task)
}

func (h *learningHandler) deleteTask(c *gin.Context) {
	if err := h.service.DeleteTask(c.Request.Context(), c.Param("taskID")); err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, gin.H{"deleted": true})
}

func (h *learningHandler) checkInTasks(c *gin.Context) {
	var request checkInRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	if err := h.service.CheckInTasks(c.Request.Context(), request.TaskIDs); err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, gin.H{"checkedIn": true})
}

func (h *learningHandler) listMaterials(c *gin.Context) {
	materials, err := h.service.ListMaterials(c.Request.Context(), c.Param("taskID"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	data := make([]materialResponse, 0, len(materials))
	for _, material := range materials {
		links, err := h.service.GetMaterialLinks(c.Request.Context(), material.ID)
		if err != nil {
			writeLearningError(c, err)
			return
		}
		data = append(data, materialResponse{Material: material, Links: links})
	}
	success(c, data)
}

func (h *learningHandler) createMaterial(c *gin.Context) {
	var request materialRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	material, links, err := h.service.CreateMaterial(c.Request.Context(), c.Param("taskID"), toMaterialInput(request))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response{Code: 0, Message: "ok", Data: materialResponse{Material: material, Links: links}})
}

func (h *learningHandler) updateMaterial(c *gin.Context) {
	var request materialRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	material, links, err := h.service.UpdateMaterial(c.Request.Context(), c.Param("materialID"), toMaterialInput(request))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, materialResponse{Material: material, Links: links})
}

func (h *learningHandler) deleteMaterial(c *gin.Context) {
	if err := h.service.DeleteMaterial(c.Request.Context(), c.Param("materialID")); err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, gin.H{"deleted": true})
}

func (h *learningHandler) listNotes(c *gin.Context) {
	notes, err := h.service.ListNotes(c.Request.Context(), c.Param("materialID"))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, notes)
}

func (h *learningHandler) createNote(c *gin.Context) {
	var request noteRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	note, err := h.service.CreateNote(c.Request.Context(), c.Param("materialID"), toNoteInput(request))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response{Code: 0, Message: "ok", Data: note})
}

func (h *learningHandler) updateNote(c *gin.Context) {
	var request noteRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	note, err := h.service.UpdateNote(c.Request.Context(), c.Param("noteID"), toNoteInput(request))
	if err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, note)
}

func (h *learningHandler) deleteNote(c *gin.Context) {
	if err := h.service.DeleteNote(c.Request.Context(), c.Param("noteID")); err != nil {
		writeLearningError(c, err)
		return
	}
	success(c, gin.H{"deleted": true})
}

func toTaskInput(request taskRequest) service.SaveTaskInput {
	return service.SaveTaskInput{Title: request.Title, Description: request.Description, Status: request.Status}
}

func toMaterialInput(request materialRequest) service.SaveMaterialInput {
	links := make([]service.MaterialLinkInput, 0, len(request.Links))
	for _, link := range request.Links {
		links = append(links, service.MaterialLinkInput{Name: link.Name, URL: link.URL})
	}
	return service.SaveMaterialInput{Title: request.Title, Type: request.Type, Links: links}
}

func toNoteInput(request noteRequest) service.SaveNoteInput {
	return service.SaveNoteInput{Title: request.Title, Content: request.Content}
}

func bindLearningJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 400, Message: "请求数据格式不正确", Data: nil})
		return false
	}
	return true
}

func writeLearningError(c *gin.Context, err error) {
	switch {
	case service.IsNotFound(err):
		c.JSON(http.StatusNotFound, response{Code: 404, Message: "学习资源不存在", Data: nil})
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, response{Code: 400, Message: err.Error(), Data: nil})
	default:
		c.Error(err).Type = gin.ErrorTypePrivate
		c.JSON(http.StatusInternalServerError, response{Code: 500, Message: "暂时无法处理学习数据", Data: nil})
	}
}
