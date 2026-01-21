package config

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type ZapGormLogger struct {
	Logger *zap.Logger
}

func (z *ZapGormLogger) LogMode(level gormLogger.LogLevel) gormLogger.Interface {
	// ignore
	return z
}

func (z *ZapGormLogger) Info(ctx context.Context, s string, i ...interface{}) {
	if z.Logger.Level().Enabled(zap.InfoLevel) {
		z.Logger.Info(s, zap.Any("args", i))
	}
}

func (z *ZapGormLogger) Warn(ctx context.Context, s string, i ...interface{}) {
	if z.Logger.Level().Enabled(zap.WarnLevel) {
		z.Logger.Warn(s, zap.Any("args", i))
	}
}

func (z *ZapGormLogger) Error(ctx context.Context, s string, i ...interface{}) {
	if z.Logger.Level().Enabled(zap.ErrorLevel) {
		z.Logger.Error(s, zap.Any("args", i))
	}
}

func (z *ZapGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if z.Logger.Level().Enabled(zap.DebugLevel) {
		sql, rows := fc()
		z.Logger.Debug("sql", zap.String("sql", sql), zap.Int64("rows", rows))
	}
}

func NewZapGormLogger(logger *zap.Logger) *ZapGormLogger {
	return &ZapGormLogger{
		Logger: logger,
	}
}

func NewGorm(config *Config, logger *zap.Logger) *gorm.DB {
	dbDsn := config.DB_DSN
	if dbDsn == "" {
		logger.Debug("DB_DSN is empty")
		return nil
	}
	gormDB, err := gorm.Open(mysql.Open(dbDsn), &gorm.Config{
		SkipDefaultTransaction: true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			TablePrefix:   "gs_",
		},
		Logger: NewZapGormLogger(logger),
	})
	if err != nil {
		logger.Error("failed to connect database", zap.Error(err))
		return nil
	}
	return gormDB
}
