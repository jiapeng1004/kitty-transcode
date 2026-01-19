package http

import (
	"gin-statistic/common"
	"gin-statistic/service/aksk"
	"gin-statistic/service/session"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthHandler 认证相关 HTTP 处理器
type AuthHandler struct {
	akskService  aksk.AKSKService
	sessionStore session.SessionStore
	logger       *zap.Logger
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(
	akskService aksk.AKSKService,
	sessionStore session.SessionStore,
	logger *zap.Logger,
) *AuthHandler {
	return &AuthHandler{
		akskService:  akskService,
		sessionStore: sessionStore,
		logger:       logger,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	AK string `json:"ak" binding:"required"`
	SK string `json:"sk" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	SessionID string `json:"session_id"`
	AK        string `json:"ak"`
	ExpiresAt string `json:"expires_at"`
}

// Login 用户登录（验证 AK/SK 并创建 Session）
// @Summary 用户登录
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录请求"
// @Success 200 {object} LoginResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, common.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "invalid request payload",
		})
		return
	}

	// 验证 AK/SK
	client, err := h.akskService.GetClientByAK(c, req.AK)
	if err != nil {
		c.JSON(http.StatusUnauthorized, common.ErrorResponseDTO{
			Code:  http.StatusUnauthorized,
			Error: "invalid ak or sk",
		})
		return
	}

	if client.Sk != req.SK {
		c.JSON(http.StatusUnauthorized, common.ErrorResponseDTO{
			Code:  http.StatusUnauthorized,
			Error: "invalid ak or sk",
		})
		return
	}

	// 创建 Session（24小时有效期）
	sess, err := h.sessionStore.Create(client.Id, client.Ak, 24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.ErrorResponseDTO{
			Code:  http.StatusInternalServerError,
			Error: "failed to create session",
		})
		return
	}

	// 设置 Cookie
	c.SetCookie(
		SessionCookieName,
		sess.ID,
		int(24*time.Hour.Seconds()),
		"/",
		"",
		false, // 开发环境使用 http，生产环境改为 true
		true,  // HttpOnly
	)

	c.JSON(http.StatusOK, LoginResponse{
		SessionID: sess.ID,
		AK:        client.Ak,
		ExpiresAt: sess.ExpiresAt.Format(time.RFC3339),
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Tags Auth
// @Success 200 {object} map[string]string
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID, err := c.Cookie(SessionCookieName)
	if err == nil && sessionID != "" {
		_ = h.sessionStore.Delete(sessionID)
	}

	// 清除 Cookie
	c.SetCookie(SessionCookieName, "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}

// GetCurrentUser 获取当前登录用户信息
// @Summary 获取当前用户
// @Tags Auth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	user, exists := GetUserContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ak":        user.AK,
		"client_id": user.ClientID,
	})
}

// Register 用户注册
// @Summary 用户注册
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "注册请求"
// @Success 200 {object} LoginResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(context *gin.Context) {
	var req LoginRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusBadRequest, common.ErrorResponseDTO{
			Code:  http.StatusBadRequest,
			Error: "invalid request payload",
		})
		return
	}
	_, err := h.akskService.CreateClient(context, req.AK, req.SK)
	if err != nil {
		context.JSON(http.StatusInternalServerError, common.ErrorResponseDTO{
			Code:  http.StatusInternalServerError,
			Error: "failed to create client",
		})
	} else {
		context.JSON(http.StatusOK, gin.H{})
	}
}
