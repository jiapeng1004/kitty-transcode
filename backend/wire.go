//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"gin-statistic/entity/entity"
	service2 "gin-statistic/entity/service"
	grpc2 "gin-statistic/grpc"
	pb2 "gin-statistic/grpc/pb/proto"
	http3 "gin-statistic/http"
	"gin-statistic/infra"
	"gin-statistic/repo"
	"gin-statistic/service/aksk"
	"gin-statistic/service/callback"
	"gin-statistic/service/click"
	ffmpeginfra "gin-statistic/service/ffmpeg"
	fileinfra "gin-statistic/service/file"
	"gin-statistic/service/mongodb"
	"gin-statistic/service/session"
	"gin-statistic/service/transcode"
	"net/http"
	"os"

	gormify "gitee.com/jiapengCode/gormify"

	"github.com/google/wire"
	"go.uber.org/zap"
)

type App struct {
	HTTPServer *http3.Server
	GRPCServer *grpc2.Server
	Logger     *zap.Logger
}

func NewApp(httpServer *http3.Server, grpcServer *grpc2.Server, logger *zap.Logger) (*App, error) {
	return &App{
		HTTPServer: httpServer,
		GRPCServer: grpcServer,
		Logger:     logger,
	}, nil
}

func (receiver *App) Start() {
	// 启动HTTP服务器
	go func() {
		if err := receiver.HTTPServer.Start(); err != nil && err != http.ErrServerClosed {
			receiver.Logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	go func() {
		if err := receiver.GRPCServer.Start(); err != nil && err != http.ErrServerClosed {
			receiver.Logger.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()
}
func (receiver *App) Stop(ctx context.Context) error {
	// 优雅关闭服务器
	if err := receiver.HTTPServer.Shutdown(ctx); err != nil {
		receiver.Logger.Error("Server forced to shutdown", zap.Error(err))
		os.Exit(1)
	}
	if err := receiver.GRPCServer.Stop(ctx); err != nil {
		receiver.Logger.Error("Failed to stop gRPC server", zap.Error(err))
		os.Exit(1)
	}
	return nil
}

// HTTPConfigProvider
func provideHTTPConfig(config *infra.Config) *http3.Config {
	return &http3.Config{
		Port: config.HTTPPort,
	}
}

// GrpcConfigProvider
func provideGrpcConfig(config *infra.Config) *grpc2.Config {
	return &grpc2.Config{
		Port: config.GRPCPort,
	}
}

// LookupSKFuncProvider for HTTP
func provideLookupSKFunc(akskService aksk.AKSKService) func(ak string) (string, error) {
	return func(ak string) (string, error) {
		client, err := akskService.GetClientByAK(context.Background(), ak)
		if err != nil {
			return "", err
		}
		return client.Sk, nil
	}
}

// LookupSKFuncProvider for gRPC
func provideGRPCLookupSKFunc(akskService aksk.AKSKService) func(ctx context.Context, ak string) (string, error) {
	return func(ctx context.Context, ak string) (string, error) {
		client, err := akskService.GetClientByAK(context.Background(), ak)
		if err != nil {
			return "", err
		}
		return client.Sk, nil
	}
}

// SessionStoreProvider
func provideSessionStore() session.SessionStore {
	return session.NewMemorySessionStore()
}

var appSet = wire.NewSet(
	infra.LoadConfig,
	infra.NewLogger,
	NewApp,
	provideHTTPConfig,
	provideGrpcConfig,

	// 基础设施
	mongodb.NewMongoDB,
	repo.NewMongoClickRepository, wire.Bind(new(repo.ClickRepository), new(*repo.MongoClickRepository)),
	repo.NewDbTranscodeTaskRepository, wire.Bind(new(repo.TranscodeTaskRepository), new(*repo.DbTranscodeTaskRepository)),
	//repo.NewFileClientRepository, wire.Bind(new(repo.ClientRepository), new(*repo.FileClientRepository)),
	repo.NewDbClientRepository, wire.Bind(new(repo.ClientRepository), new(*repo.DbClientRepository)),

	// gorm
	infra.NewGorm,
	gormify.NewDefaultDbProvider, wire.Bind(new(gormify.DbProvider), new(*gormify.DefaultDbProvider)),

	fileinfra.NewLocalizer, wire.Bind(new(transcode.SourceLocalizer), new(*fileinfra.LocalizerImpl)),
	ffmpeginfra.NewExecutor, wire.Bind(new(transcode.TranscodeExecutor), new(*ffmpeginfra.ExecutorImpl)),
	callback.NewHTTPNotifier, wire.Bind(new(transcode.TaskNotifier), new(*callback.HTTPNotifier)),

	// 领域服务
	service2.NewClickService, wire.Bind(new(service2.ClickService), new(*service2.ClickServiceImpl)),
	service2.NewTranscodeDomainService, wire.Bind(new(service2.TranscodeDomainService), new(*service2.TranscodeDomainServiceImpl)),

	// 应用服务
	click.NewClickService, wire.Bind(new(click.ClickService), new(*click.ClickServiceImpl)),
	transcode.NewTranscodeService, wire.Bind(new(transcode.TranscodeService), new(*transcode.TranscodeServiceImpl)),
	aksk.NewAKSKService, wire.Bind(new(aksk.AKSKService), new(*aksk.AKSKServiceImpl)),

	// HTTP Handler 与 Server
	http3.NewClickHandler,
	http3.NewTranscodeHandler,
	http3.NewAuthHandler,
	provideLookupSKFunc,
	provideGRPCLookupSKFunc,
	provideSessionStore,
	http3.NewServer,

	// gRPC Service
	grpc2.NewServer,
	grpc2.NewClickServiceServer, wire.Bind(new(pb2.ClickServiceServer), new(*grpc2.ClickServiceServer)),
	grpc2.NewTranscodeServiceServer, wire.Bind(new(pb2.TranscodeServiceServer), new(*grpc2.TranscodeServiceServer)),
)

// InitializeApp 初始化应用程序所有组件
func InitializeApp(configPath string) (app *App, err error) {
	wire.Build(appSet)
	return nil, nil
}

func autoMigrateFunc(provider gormify.DbProvider) func() error {
	return func() error {
		Db, err := provider.ProviderDb(context.Background())
		if err != nil {
			return err
		}
		return Db.AutoMigrate(&entity.Click{})
	}
}

// GetAutoMigrateFunc 初始化数据库
func GetAutoMigrateFunc(configPath string) (func() error, error) {
	wire.Build(
		infra.LoadConfig,
		infra.NewLogger,
		infra.NewGorm,
		gormify.NewDefaultDbProvider, wire.Bind(new(gormify.DbProvider), new(*gormify.DefaultDbProvider)),
		autoMigrateFunc,
	)
	return nil, nil
}
