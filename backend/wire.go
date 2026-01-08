//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"gin-statistic/internal/application/service"
	"gin-statistic/internal/config"
	entity2 "gin-statistic/internal/domain/entity"
	domainservice "gin-statistic/internal/domain/service"
	"gin-statistic/internal/infrastructure/callback"
	ffmpeginfra "gin-statistic/internal/infrastructure/ffmpeg"
	fileinfra "gin-statistic/internal/infrastructure/file"
	grpc "gin-statistic/internal/infrastructure/grpc"
	pb "gin-statistic/internal/infrastructure/grpc/pb/proto"
	http2 "gin-statistic/internal/infrastructure/http"
	"gin-statistic/internal/infrastructure/mongodb"
	"gin-statistic/internal/infrastructure/repository"
	"gin-statistic/internal/infrastructure/session"
	"gin-statistic/internal/logger"
	"net/http"
	"os"

	"github.com/google/wire"
	"go.uber.org/zap"
)

type App struct {
	HTTPServer *http2.Server
	GRPCServer *grpc.Server
	Logger     *zap.Logger
}

func NewApp(httpServer *http2.Server, grpcServer *grpc.Server, logger *zap.Logger) (*App, error) {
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
func provideHTTPConfig(config *config.Config) *http2.Config {
	return &http2.Config{
		Port: config.HTTPPort,
	}
}

// GrpcConfigProvider
func provideGrpcConfig(config *config.Config) *grpc.Config {
	return &grpc.Config{
		Port: config.GRPCPort,
	}
}

// LookupSKFuncProvider for HTTP
func provideLookupSKFunc(akskService service.AKSKService) func(ak string) (string, error) {
	return func(ak string) (string, error) {
		client, err := akskService.GetClientByAK(ak)
		if err != nil {
			return "", err
		}
		return client.Sk, nil
	}
}

// LookupSKFuncProvider for gRPC
func provideGRPCLookupSKFunc(akskService service.AKSKService) func(ctx context.Context, ak string) (string, error) {
	return func(ctx context.Context, ak string) (string, error) {
		client, err := akskService.GetClientByAK(ak)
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
	config.LoadConfig,
	logger.NewLogger,
	NewApp,
	provideHTTPConfig,
	provideGrpcConfig,

	// 基础设施
	mongodb.NewMongoDB,
	repository.NewMongoClickRepository, wire.Bind(new(entity2.ClickRepository), new(*repository.MongoClickRepository)),
	repository.NewFileTranscodeTaskRepository, wire.Bind(new(entity2.TranscodeTaskRepository), new(*repository.FileTranscodeTaskRepository)),
	repository.NewFileClientRepository, wire.Bind(new(entity2.ClientRepository), new(*repository.FileClientRepository)),
	fileinfra.NewLocalizer, wire.Bind(new(service.SourceLocalizer), new(*fileinfra.LocalizerImpl)),
	ffmpeginfra.NewExecutor, wire.Bind(new(service.TranscodeExecutor), new(*ffmpeginfra.ExecutorImpl)),
	callback.NewHTTPNotifier, wire.Bind(new(service.TaskNotifier), new(*callback.HTTPNotifier)),
	grpc.NewServer,
	grpc.NewClickServiceServer, wire.Bind(new(pb.ClickServiceServer), new(*grpc.ClickServiceServer)),

	// 领域服务
	domainservice.NewClickService, wire.Bind(new(domainservice.ClickService), new(*domainservice.ClickServiceImpl)),
	domainservice.NewTranscodeDomainService, wire.Bind(new(domainservice.TranscodeDomainService), new(*domainservice.TranscodeDomainServiceImpl)),

	// 应用服务
	service.NewClickApplicationService, wire.Bind(new(service.ClickApplicationService), new(*service.ClickApplicationServiceImpl)),
	service.NewTranscodeApplicationService, wire.Bind(new(service.TranscodeApplicationService), new(*service.TranscodeApplicationServiceImpl)),
	service.NewAKSKService, wire.Bind(new(service.AKSKService), new(*service.AKSKServiceImpl)),

	// HTTP Handler 与 Server
	http2.NewClickHandler,
	http2.NewTranscodeHandler,
	http2.NewAuthHandler,
	provideLookupSKFunc,
	provideGRPCLookupSKFunc,
	provideSessionStore,
	http2.NewServer,
)

// InitializeApp 初始化应用程序所有组件
func InitializeApp() (app *App, err error) {
	wire.Build(appSet)
	return nil, nil
}
