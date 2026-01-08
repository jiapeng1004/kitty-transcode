package logger

import (
	"gin-statistic/internal/config"
	"log"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// NewLogger 创建一个新的Zap日志实例
func NewLogger(config *config.Config) (*zap.Logger, error) {
	// 配置编码器
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	// 创建编码器
	encoder := zapcore.NewConsoleEncoder(encoderConfig)
	// 设置日志级别
	var level zapcore.Level
	switch config.LogLevel {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	case "panic":
		level = zapcore.PanicLevel
	case "fatal":
		level = zapcore.FatalLevel
	default:
		level = zapcore.InfoLevel
	}
	cores := make([]zapcore.Core, 0)
	// 配置输出
	if config.LogFile != "" {
		dir := filepath.Dir(config.LogFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create log directory: %v", err)
		}
		file, err := os.OpenFile(config.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		output := zapcore.AddSync(file)
		// 创建核心
		core := zapcore.NewCore(
			encoder,
			output,
			level,
		)
		cores = append(cores, core)
	}
	consoleWriter := zapcore.AddSync(os.Stdout)
	cores = append(cores, zapcore.NewCore(encoder, consoleWriter, level))
	allCore := zapcore.NewTee(cores...)
	return zap.New(allCore, zap.AddCaller(), zap.AddCallerSkip(1)), nil
}
