package http

import (
	"gin-statistic/internal/application/dto"
	"gin-statistic/internal/application/service"
	"gin-statistic/pkg/errs"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ClickHandler struct {
	clickAppService service.ClickApplicationService
	logger          *zap.Logger
}

func NewClickHandler(clickAppService service.ClickApplicationService, log *zap.Logger) *ClickHandler {
	return &ClickHandler{
		clickAppService: clickAppService,
		logger:          log,
	}
}

// CreateClick
// @Summary 创建点击记录
// @Description 创建点击记录
// @Tags 点击记录
// @Accept application/json
// @Produce application/json
// @Param request body dto.ClickRequestDTO true "点击记录请求参数"
// @Success 201 {object} dto.ClickResponseDTO
// @Router /clicks [post]
func (h *ClickHandler) CreateClick(c *gin.Context) {
	var req dto.ClickRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "Invalid request payload",
		})
		return
	}

	h.logger.Info("Creating new click record", zap.Any("request", req))
	response, err := h.clickAppService.CreateClick(&req)
	if err != nil {
		h.logger.Error("Failed to create click record", zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "Invalid request payload",
		})
		return
	}

	h.logger.Info("Click record created successfully", zap.Any("response", response))
	c.JSON(http.StatusCreated, response)
}

func (h *ClickHandler) GetClickCount(c *gin.Context) {
	h.logger.Info("Getting click count")
	count, err := h.clickAppService.GetClickCount()
	if err != nil {
		h.logger.Error("Failed to get click count", zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "Invalid request payload",
		})
		return
	}

	h.logger.Info("Got click count successfully", zap.Int64("count", count.Count))
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *ClickHandler) GetClickByID(c *gin.Context) {
	id := c.Param("id")
	h.logger.Info("Getting click by ID", zap.String("id", id))
	click, err := h.clickAppService.GetClickByID(id)
	if err != nil {
		h.logger.Error("Click not found", zap.String("id", id), zap.Error(err))
		c.JSON(http.StatusNotFound, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "Invalid request payload",
		})
		return
	}

	h.logger.Info("Got click by ID successfully", zap.String("id", id))
	c.JSON(http.StatusOK, click)
}

// GetAllClicks
// @Summary 获取所有点击记录
// @Description 获取所有点击记录
// @Tags 点击记录
// @Produce json
func (h *ClickHandler) GetAllClicks(c *gin.Context) {
	h.logger.Info("Getting all clicks")
	clicks, err := h.clickAppService.GetAllClicks()
	if err != nil {
		h.logger.Error("Failed to get all clicks", zap.Error(err))
		c.JSON(http.StatusInternalServerError, &errs.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "Invalid request payload",
		})
		return
	}

	h.logger.Info("Got all clicks successfully", zap.Int("count", len(clicks)))
	c.JSON(http.StatusOK, clicks)
}
