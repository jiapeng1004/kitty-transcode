// @title Click Reporting Service API
// @version 1.0
// @description API documentation for the Click Reporting Service
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8051
// @BasePath /api

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"flag"
	"fmt"
	_ "gin-statistic/config"
	_ "gin-statistic/docs"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// 版本信息，将在构建时通过ldflags注入
var (
	Version     = "development"
	BuildTime   = ""
	GitCommit   = ""
	ConfigPath  = flag.String("cp", "application.yaml", "指定配置文件路径，默认application.yaml")
	AutoMigrate = flag.Bool("auto_migrate", false, "是否自动迁移数据库")
)

//go:generate go env -w GOPROXY=https://goproxy.cn,direct
//go:generate wire .
//go:generate swag init -g main.go -o docs
func main() {

	flag.Parse()
	// 首先打印版本信息，确保注入正常
	fmt.Printf("Version: %s\n", Version)
	fmt.Printf("BuildTime: %s\n", BuildTime)
	fmt.Printf("GitCommit: %s\n", GitCommit)

	// 迁移数据
	if *AutoMigrate {
		migFunc, err := GetAutoMigrateFunc(*ConfigPath)
		if err != nil {
			fmt.Printf("Failed to migrate database: %v", err)
			os.Exit(1)
		}
		err = migFunc()
		if err != nil {
			fmt.Printf("Failed to migrate database: %v", err)
		}
		os.Exit(0)
	}

	{ // 初始化应用程序组件
		app, err := InitializeApp(*ConfigPath)
		if err != nil {
			fmt.Printf("Failed to initialize application: %v", err)
		}
		logger := app.Logger
		// 启动服务器
		app.Start()
		// 等待中断信号以优雅地关闭服务器
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		logger.Info("Received interrupt signal, shutting down...")
		// 设置关闭超时时间
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// 关闭服务器
		err = app.Stop(ctx)
		if err != nil {
			logger.Error("Failed to stop server: %v", zap.Error(err))
			os.Exit(1)
		}
		logger.Info("Server exited gracefully")
	}
}
