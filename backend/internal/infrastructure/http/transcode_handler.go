package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"gin-statistic/internal/application/dto"
	appservice "gin-statistic/internal/application/service"
	"gin-statistic/pkg/errs"
)

// TranscodeHandler 处理转码相关的HTTP请求
type TranscodeHandler struct {
	appService appservice.TranscodeApplicationService
	logger     *zap.Logger
}

// NewTranscodeHandler 创建 TranscodeHandler 实例
func NewTranscodeHandler(
	appService appservice.TranscodeApplicationService,
	log *zap.Logger,
) *TranscodeHandler {
	return &TranscodeHandler{
		appService: appService,
		logger:     log,
	}
}

// CreateTask
// @Summary 创建转码任务
// @Description 创建一个新的转码任务并异步开始执行
// @Tags 转码任务
// @Accept application/json
// @Produce application/json
// @Param request body dto.CreateTranscodeTaskRequest true "转码任务请求参数"
// @Success 201 {object} dto.CreateTranscodeTaskResponse
// @Router /transcode/tasks [post]
func (h *TranscodeHandler) CreateTask(c *gin.Context) {
	var req dto.CreateTranscodeTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid create transcode task payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "invalid request payload",
		})
		return
	}

	resp, err := h.appService.CreateTask(&req)
	if err != nil {
		h.logger.Error("Failed to create transcode task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusInternalServerError,
			Error: "failed to create task",
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetTaskByID
// @Summary 获取转码任务详情
// @Description 根据ID获取转码任务详情
// @Tags 转码任务
// @Produce application/json
// @Param id path string true "任务ID"
// @Success 200 {object} dto.TranscodeTaskResponse
// @Router /transcode/tasks/{id} [get]
func (h *TranscodeHandler) GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.appService.GetTaskByID(id)
	if err != nil {
		h.logger.Error("Transcode task not found", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusNotFound, &errs.ErrorResponseDTO{
			Code:  http.StatusNotFound,
			Error: "task not found",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListTasks 获取所有任务列表
// @Summary 获取任务列表
// @Tags 转码任务
// @Produce application/json
// @Success 200 {array} dto.TranscodeTaskResponse
// @Router /transcode/tasks [get]
func (h *TranscodeHandler) ListTasks(c *gin.Context) {
	tasks, err := h.appService.ListTasks()
	if err != nil {
		h.logger.Error("Failed to list tasks", zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusInternalServerError,
			Error: "failed to list tasks",
		})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// DeleteTask 删除任务
// @Summary 删除任务
// @Tags 转码任务
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]string
// @Router /transcode/tasks/{id} [delete]
func (h *TranscodeHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.appService.DeleteTask(id); err != nil {
		h.logger.Error("Failed to delete task", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusInternalServerError,
			Error: "failed to delete task",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}

// PauseTask 暂停任务
// @Summary 暂停任务
// @Tags 转码任务
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]string
// @Router /transcode/tasks/{id}/pause [post]
func (h *TranscodeHandler) PauseTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.appService.PauseTask(id); err != nil {
		h.logger.Error("Failed to pause task", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task paused"})
}

// ResumeTask 恢复任务
// @Summary 恢复任务
// @Tags 转码任务
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]string
// @Router /transcode/tasks/{id}/resume [post]
func (h *TranscodeHandler) ResumeTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.appService.ResumeTask(id); err != nil {
		h.logger.Error("Failed to resume task", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task resumed"})
}

// UpdatePriority 更新任务优先级
// @Summary 更新任务优先级
// @Tags 转码任务
// @Accept application/json
// @Produce application/json
// @Param id path string true "任务ID"
// @Param request body dto.UpdatePriorityRequest true "优先级请求"
// @Success 200 {object} map[string]string
// @Router /transcode/tasks/{id}/priority [put]
func (h *TranscodeHandler) UpdatePriority(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePriorityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid update priority payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "invalid request payload",
		})
		return
	}

	if err := h.appService.UpdatePriority(id, req.Priority); err != nil {
		h.logger.Error("Failed to update priority", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "priority updated"})
}

// ForceRunTask 强制触发任务执行（无视调度并行度）
// @Summary 强制执行任务
// @Tags 转码任务
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]string
// @Router /transcode/tasks/{id}/force [post]
func (h *TranscodeHandler) ForceRunTask(c *gin.Context) {
	id := c.Param("id")
	go h.appService.RunTask(id)
	c.JSON(http.StatusOK, gin.H{"message": "task force started"})
}
