package http

import (
	"context"
	"fmt"
	"gin-statistic/service"
	"io"
	"net/http"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

type Server struct {
	engine           *gin.Engine
	port             string
	transcodeHandler *TranscodeHandler
	authHandler      *AuthHandler
	logger           *zap.Logger
	server           *http.Server
	sessionStore     service.ISession
	lookupSK         func(ak string) (string, error)
}

// Config 定义HTTP服务器配置
type Config struct {
	Port string
}

func NewServer(
	config *Config,
	transcodeHandler *TranscodeHandler,
	authHandler *AuthHandler,
	logger *zap.Logger,
	sessionStore service.ISession,
	lookupSK func(ak string) (string, error),
) *Server {
	// 创建 Gin 引擎
	engine := gin.New()

	// 添加 Zap 日志中间件
	engine.Use(ginzap.Ginzap(logger, "", true))

	// 添加恢复中间件
	engine.Use(gin.Recovery())

	// 创建 HTTP 服务器
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", config.Port),
		Handler: engine,
	}

	return &Server{
		engine:           engine,
		port:             config.Port,
		transcodeHandler: transcodeHandler,
		authHandler:      authHandler,
		logger:           logger,
		server:           server,
		sessionStore:     sessionStore,
		lookupSK:         lookupSK,
	}
}

// SetupRoutes 设置路由
func (s *Server) SetupRoutes() {
	// 添加Swagger路由
	s.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 创建混合认证中间件
	mixedAuth := NewMixedAuthMiddleware(s.sessionStore, s.lookupSK)

	api := s.engine.Group("/api")
	{
		// 认证相关路由（不需要认证）
		auth := api.Group("/auth")
		{
			auth.POST("/login", s.authHandler.Login)
			auth.POST("/logout", s.authHandler.Logout)
			// 注册
			auth.POST("/register", s.authHandler.Register)
			auth.GET("/me", mixedAuth, s.authHandler.GetCurrentUser)
		}

		// 转码任务（需要认证）
		transcode := api.Group("/transcode", mixedAuth)
		{
			transcode.POST("/tasks", s.transcodeHandler.CreateTask)
			transcode.GET("/tasks", s.transcodeHandler.ListTasks)
			transcode.GET("/tasks/:id", s.transcodeHandler.GetTaskByID)
			transcode.DELETE("/tasks/:id", s.transcodeHandler.DeleteTask)
			transcode.POST("/tasks/:id/pause", s.transcodeHandler.PauseTask)
			transcode.POST("/tasks/:id/resume", s.transcodeHandler.ResumeTask)
			transcode.PUT("/tasks/:id/priority", s.transcodeHandler.UpdatePriority)
			transcode.POST("/tasks/:id/force", s.transcodeHandler.ForceRunTask)
		}
		// hello接口
		api.GET("/hello/*path", func(c *gin.Context) {
			//打印完整url
			s.logger.Info("Request URL:", zap.String("url", c.Request.URL.String()))
			c.JSON(http.StatusOK, gin.H{
				"message": "Hello, World!",
			})
		})
		api.POST("/hello/*path", func(c *gin.Context) {
			// 打印完整url
			s.logger.Info("Request URL:", zap.String("url", c.Request.URL.String()))
			// 打印请求体字符串
			body := c.Request.Body
			bodyBytes, _ := io.ReadAll(body)
			s.logger.Info("Request Body:", zap.String("body", string(bodyBytes)))
			c.JSON(http.StatusOK, gin.H{})
		})
	}
}

// Start 启动HTTP服务器
func (s *Server) Start() error {
	s.SetupRoutes()
	s.logger.Debug("HTTP server configuration", zap.String("port", s.port))
	s.logger.Info("Starting HTTP server")
	return s.server.ListenAndServe()
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down HTTP server")
	err := s.server.Shutdown(ctx)
	if err != nil {
		s.logger.Error("Failed to shutdown HTTP server gracefully", zap.Error(err))
		return err
	}
	s.logger.Info("HTTP server shutdown successfully")
	return nil
}
