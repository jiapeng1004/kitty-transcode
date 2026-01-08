package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-statistic/internal/infrastructure/auth"
)

// NewAKSKAuthMiddleware 创建一个基于 AK/SK 的 Gin 中间件
// lookupSK 负责根据 ak 查询 sk（例如通过 AKSKService.GetClientByAK）。
func NewAKSKAuthMiddleware(lookupSK func(ak string) (string, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		values := c.Request.URL.Query()
		if auth.VerifySignedQuery(values, func(ak string) (string, error) { return lookupSK(ak) }) == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
			return
		}
		c.Next()
	}
}
