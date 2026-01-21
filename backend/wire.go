//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"gin-statistic/config"
	entity2 "gin-statistic/entity"
	grpc2 "gin-statistic/grpc"
	pb2 "gin-statistic/grpc/pb/proto"
	http3 "gin-statistic/http"
	"gin-statistic/repo"
	"gin-statistic/service"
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
func provideHTTPConfig(config *config.Config) *http3.Config {
	return &http3.Config{
		Port: config.HTTPPort,
	}
}

// GrpcConfigProvider
func provideGrpcConfig(config *config.Config) *grpc2.Config {
	return &grpc2.Config{
		Port: config.GRPCPort,
	}
}

// LookupSKFuncProvider for HTTP
func provideLookupSKFunc(akskService service.IAKSKService) func(ak string) (string, error) {
	return func(ak string) (string, error) {
		client, err := akskService.GetClientByAK(context.Background(), ak)
		if err != nil {
			return "", err
		}
		return client.Sk, nil
	}
}

// LookupSKFuncProvider for gRPC
func provideGRPCLookupSKFunc(akskService service.IAKSKService) func(ctx context.Context, ak string) (string, error) {
	return func(ctx context.Context, ak string) (string, error) {
		client, err := akskService.GetClientByAK(context.Background(), ak)
		if err != nil {
			return "", err
		}
		return client.Sk, nil
	}
}

// SessionStoreProvider
func provideSessionStore() service.ISession {
	return service.NewMemorySessionStore()
}

func provideSchedulerConcurrency(config *config.Config) int {
	return config.SchedulerConcurrency
}

var appSet = wire.NewSet(
	config.LoadConfig,
	config.NewLogger,
	NewApp,
	provideHTTPConfig,
	provideGrpcConfig,
	provideSchedulerConcurrency,

	config.NewGorm,
	gormify.NewDefaultDbProvider, wire.Bind(new(gormify.DbProvider), new(*gormify.DefaultDbProvider)),

	repo.NewDbTranscodeTaskRepository, wire.Bind(new(repo.TranscodeTaskRepository), new(*repo.DbTranscodeTaskRepository)),
	repo.NewDbClientRepository, wire.Bind(new(repo.ClientRepository), new(*repo.DbClientRepository)),

	service.NewLocalizer, wire.Bind(new(service.SourceLocalizer), new(*service.LocalizerImpl)),
	service.NewExecutor, wire.Bind(new(service.TranscodeExecutor), new(*service.ExecutorImpl)),
	service.NewHTTPNotifier, wire.Bind(new(service.TaskNotifier), new(*service.HTTPNotifier)),

	service.NewTranscodeService, wire.Bind(new(service.ITranscodeService), new(*service.OTranscodeService)),
	service.NewAKSKService, wire.Bind(new(service.IAKSKService), new(*service.OAKSKService)),

	service.NewTaskScheduler, wire.Bind(new(service.TaskExecutor), new(*service.TranscodeServiceExecutor)),
	service.NewTranscodeServiceExecutor,

	http3.NewTranscodeHandler,
	http3.NewAuthHandler,
	provideLookupSKFunc,
	provideGRPCLookupSKFunc,
	provideSessionStore,
	http3.NewServer,

	grpc2.NewServer,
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
		return Db.AutoMigrate(&entity2.Client{}, &entity2.TranscodeTask{})
	}
}

// GetAutoMigrateFunc 初始化数据库
func GetAutoMigrateFunc(configPath string) (func() error, error) {
	wire.Build(
		config.LoadConfig,
		config.NewLogger,
		config.NewGorm,
		gormify.NewDefaultDbProvider, wire.Bind(new(gormify.DbProvider), new(*gormify.DefaultDbProvider)),
		autoMigrateFunc,
	)
	return nil, nil
}
