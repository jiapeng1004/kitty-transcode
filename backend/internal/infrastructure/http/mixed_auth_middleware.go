package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-statistic/internal/infrastructure/auth"
	"gin-statistic/internal/infrastructure/session"
)

const (
	SessionCookieName = "session_id"
	ContextUserKey    = "user"
)

// UserContext 存储在请求上下文中的用户信息
type UserContext struct {
	ClientID string
	AK       string
	IsAdmin  bool
}

// NewMixedAuthMiddleware 创建混合认证中间件（支持 Session 或 AK/SK）
// 优先检查 Cookie Session，如果没有则尝试 AK/SK 验签
func NewMixedAuthMiddleware(
	sessionStore session.SessionStore,
	lookupSK func(ak string) (string, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 尝试 Cookie Session 认证
		if sessionID, err := c.Cookie(SessionCookieName); err == nil && sessionID != "" {
			if sess, err := sessionStore.Get(sessionID); err == nil {
				// Session 有效，设置用户上下文
				c.Set(ContextUserKey, &UserContext{
					ClientID: sess.ClientID,
					AK:       sess.AK,
					IsAdmin:  false,
				})
				c.Next()
				return
			}
		}

		// 2. 尝试 AK/SK 验签
		values := c.Request.URL.Query()
		if auth.VerifySignedQuery(values, lookupSK) == nil {
			// AK/SK 验签成功，从 query 中提取 AK
			ak := values.Get("ak")
			c.Set(ContextUserKey, &UserContext{
				ClientID: "",
				AK:       ak,
				IsAdmin:  false,
			})
			c.Next()
			return
		}

		// 3. 两种认证都失败
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required: please login or provide valid ak/sk signature",
		})
	}
}

// OptionalAuthMiddleware 可选认证中间件（不强制要求认证）
// 如果有有效认证则设置用户上下文，否则继续执行
func OptionalAuthMiddleware(
	sessionStore session.SessionStore,
	lookupSK func(ak string) (string, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试 Session
		if sessionID, err := c.Cookie(SessionCookieName); err == nil && sessionID != "" {
			if sess, err := sessionStore.Get(sessionID); err == nil {
				c.Set(ContextUserKey, &UserContext{
					ClientID: sess.ClientID,
					AK:       sess.AK,
				})
			}
		} else {
			// 尝试 AK/SK
			values := c.Request.URL.Query()
			if auth.VerifySignedQuery(values, lookupSK) == nil {
				ak := values.Get("ak")
				c.Set(ContextUserKey, &UserContext{
					AK: ak,
				})
			}
		}
		c.Next()
	}
}

// GetUserContext 从 Gin Context 获取用户信息
func GetUserContext(c *gin.Context) (*UserContext, bool) {
	user, exists := c.Get(ContextUserKey)
	if !exists {
		return nil, false
	}
	userCtx, ok := user.(*UserContext)
	return userCtx, ok
}
