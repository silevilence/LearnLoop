package httpapi

import (
	"errors"
	"net/http"

	"learnloop/internal/model"
	"learnloop/internal/service"

	"github.com/gin-gonic/gin"
)

type practiceHandler struct{ service *service.PracticeService }

func registerPracticeRoutes(api *gin.RouterGroup, practiceService *service.PracticeService) {
	h := &practiceHandler{service: practiceService}
	api.GET("/practices/todos", h.listTodos)
	api.GET("/tasks/:taskID/practices", h.listPractices)
	api.POST("/tasks/:taskID/practices", h.createPractice)
	api.GET("/practices/:practiceID", h.getPractice)
	api.PATCH("/practices/:practiceID", h.updatePractice)
	api.DELETE("/practices/:practiceID", h.deletePractice)
	api.POST("/practices/:practiceID/frequency", h.changeFrequency)
	api.GET("/practices/:practiceID/history", h.history)
	api.POST("/practices/:practiceID/start", h.start)
	api.POST("/practices/:practiceID/instances/:instanceID/table-submissions", h.submitTable)
	api.POST("/practices/:practiceID/instances/:instanceID/offline-submissions", h.submitOffline)
	api.POST("/practices/:practiceID/instances/:instanceID/reschedule-tomorrow", h.rescheduleTomorrow)
	api.GET("/practices/:practiceID/files", h.listFiles)
	api.POST("/practices/:practiceID/files", h.uploadFile)
	api.POST("/practice-instances/:instanceID/pause", h.pause)
	api.POST("/practice-instances/:instanceID/resume", h.resume)
	api.POST("/practice-instances/:instanceID/end", h.end)
	api.POST("/practice-instances/:instanceID/ignore", h.ignore)
	api.GET("/practice-files/:fileID", h.serveFile)
	api.PATCH("/practice-files/:fileID", h.updateFileRole)
	api.DELETE("/practice-files/:fileID", h.deleteFile)
}

type frequencyRequest struct {
	Frequency service.PracticeFrequency `json:"frequency"`
	Note      string                    `json:"note"`
}
type startPracticeRequest struct {
	InstanceID string `json:"instanceId"`
}
type tableSubmissionRequest struct {
	Answers []service.TableAnswer `json:"answers"`
}
type offlineSubmissionRequest struct {
	Note   string `json:"note"`
	Passed bool   `json:"passed"`
}
type practiceFileRoleRequest struct {
	Role string `json:"role"`
}

func (h *practiceHandler) listTodos(c *gin.Context) {
	todos, err := h.service.ListTodos(c.Request.Context())
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, todos)
}
func (h *practiceHandler) listPractices(c *gin.Context) {
	practices, err := h.service.ListForTask(c.Request.Context(), c.Param("taskID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, practices)
}
func (h *practiceHandler) createPractice(c *gin.Context) {
	var request service.SavePracticeInput
	if !bindLearningJSON(c, &request) {
		return
	}
	practice, err := h.service.Create(c.Request.Context(), c.Param("taskID"), request)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response{Code: 0, Message: "ok", Data: practice})
}
func (h *practiceHandler) getPractice(c *gin.Context) {
	practice, err := h.service.Get(c.Request.Context(), c.Param("practiceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, practice)
}
func (h *practiceHandler) updatePractice(c *gin.Context) {
	var request service.SavePracticeInput
	if !bindLearningJSON(c, &request) {
		return
	}
	practice, err := h.service.Update(c.Request.Context(), c.Param("practiceID"), request)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, practice)
}
func (h *practiceHandler) deletePractice(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("practiceID")); err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, gin.H{"deleted": true})
}
func (h *practiceHandler) changeFrequency(c *gin.Context) {
	var request frequencyRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	practice, err := h.service.ChangeFrequency(c.Request.Context(), c.Param("practiceID"), request.Frequency, request.Note)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, practice)
}
func (h *practiceHandler) history(c *gin.Context) {
	instances, changes, err := h.service.History(c.Request.Context(), c.Param("practiceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, gin.H{"instances": instances, "frequencyChanges": changes})
}
func (h *practiceHandler) start(c *gin.Context) {
	var request startPracticeRequest
	if !bindOptionalJSON(c, &request) {
		return
	}
	started, err := h.service.Start(c.Request.Context(), c.Param("practiceID"), request.InstanceID)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, started)
}
func (h *practiceHandler) pause(c *gin.Context) {
	instance, err := h.service.Pause(c.Request.Context(), c.Param("instanceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}
func (h *practiceHandler) resume(c *gin.Context) {
	instance, err := h.service.Resume(c.Request.Context(), c.Param("instanceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}
func (h *practiceHandler) end(c *gin.Context) {
	instance, err := h.service.End(c.Request.Context(), c.Param("instanceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}
func (h *practiceHandler) ignore(c *gin.Context) {
	instance, err := h.service.Ignore(c.Request.Context(), c.Param("instanceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}
func (h *practiceHandler) submitTable(c *gin.Context) {
	var request tableSubmissionRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	result, err := h.service.SubmitTable(c.Request.Context(), c.Param("practiceID"), c.Param("instanceID"), request.Answers)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, result)
}
func (h *practiceHandler) submitOffline(c *gin.Context) {
	var request offlineSubmissionRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	instance, err := h.service.SubmitOffline(c.Request.Context(), c.Param("practiceID"), c.Param("instanceID"), request.Note, request.Passed)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}
func (h *practiceHandler) rescheduleTomorrow(c *gin.Context) {
	instance, err := h.service.RescheduleTomorrow(c.Request.Context(), c.Param("practiceID"), c.Param("instanceID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, instance)
}

func (h *practiceHandler) listFiles(c *gin.Context) {
	files, err := h.service.ListFiles(c.Request.Context(), c.Param("practiceID"), c.Query("instanceId"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, fileResponses(files))
}
func (h *practiceHandler) uploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 400, Message: "请选择要上传的文件", Data: nil})
		return
	}
	opened, err := file.Open()
	if err != nil {
		c.Error(err).Type = gin.ErrorTypePrivate
		c.JSON(http.StatusInternalServerError, response{Code: 500, Message: "无法读取上传文件", Data: nil})
		return
	}
	defer func() {
		if err := opened.Close(); err != nil {
			c.Error(err).Type = gin.ErrorTypePrivate
		}
	}()
	stored, err := h.service.UploadFile(c.Request.Context(), c.Param("practiceID"), c.PostForm("instanceId"), c.PostForm("kind"), c.PostForm("role"), file.Filename, file.Header.Get("Content-Type"), opened)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response{Code: 0, Message: "ok", Data: fileResponse(stored)})
}
func (h *practiceHandler) serveFile(c *gin.Context) {
	file, err := h.service.GetFile(c.Request.Context(), c.Param("fileID"))
	if err != nil {
		writePracticeError(c, err)
		return
	}
	c.Header("Content-Type", file.ContentType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(file.StoragePath)
}
func (h *practiceHandler) deleteFile(c *gin.Context) {
	if err := h.service.DeleteFile(c.Request.Context(), c.Param("fileID")); err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, gin.H{"deleted": true})
}
func (h *practiceHandler) updateFileRole(c *gin.Context) {
	var request practiceFileRoleRequest
	if !bindLearningJSON(c, &request) {
		return
	}
	file, err := h.service.UpdateFileRole(c.Request.Context(), c.Param("fileID"), request.Role)
	if err != nil {
		writePracticeError(c, err)
		return
	}
	success(c, fileResponse(file))
}

type practiceFileResponse struct {
	model.PracticeFile
	URL string `json:"url"`
}

func fileResponse(file model.PracticeFile) practiceFileResponse {
	return practiceFileResponse{PracticeFile: file, URL: "/api/v1/practice-files/" + file.ID}
}
func fileResponses(files []model.PracticeFile) []practiceFileResponse {
	values := make([]practiceFileResponse, 0, len(files))
	for _, file := range files {
		values = append(values, fileResponse(file))
	}
	return values
}
func bindOptionalJSON(c *gin.Context, target any) bool {
	if c.Request.ContentLength == 0 {
		return true
	}
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, response{Code: 400, Message: "请求数据格式不正确", Data: nil})
		return false
	}
	return true
}
func writePracticeError(c *gin.Context, err error) {
	switch {
	case service.IsNotFound(err):
		c.JSON(http.StatusNotFound, response{Code: 404, Message: "练习资源不存在", Data: nil})
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, response{Code: 400, Message: err.Error(), Data: nil})
	default:
		c.Error(err).Type = gin.ErrorTypePrivate
		c.JSON(http.StatusInternalServerError, response{Code: 500, Message: "暂时无法处理练习数据", Data: nil})
	}
}
