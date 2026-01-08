package grpc

//go:generate protoc --go_out=./pb --go_opt=paths=source_relative --go-grpc_out=./pb --go-grpc_opt=paths=source_relative ./proto/click.proto
//go:generate protoc --go_out=./pb --go_opt=paths=source_relative --go-grpc_out=./pb --go-grpc_opt=paths=source_relative ./proto/transcode.proto

import (
	"context"
	"fmt"
	pb "gin-statistic/internal/infrastructure/grpc/pb/proto"
	"net"

	"google.golang.org/grpc"
)

// Server gRPC服务器
type Server struct {
	server *grpc.Server
	port   string
}

// Config 定义HTTP服务器配置
type Config struct {
	Port string
}

// NewServer 创建一个新的gRPC服务器
func NewServer(config *Config, clickServiceServer pb.ClickServiceServer,
	lookupSK func(ctx context.Context, ak string) (string, error),
) *Server {
	var opts []grpc.ServerOption

	// 添加 AK/SK 验签拦截器
	if lookupSK != nil {
		opts = append(opts,
			grpc.UnaryInterceptor(NewAKSKUnaryInterceptor(lookupSK)),
			grpc.StreamInterceptor(NewAKSKStreamInterceptor(lookupSK)),
		)
	}

	server := grpc.NewServer(opts...)

	// 注册点击服务
	pb.RegisterClickServiceServer(server, clickServiceServer)

	return &Server{
		server: server,
		port:   config.Port,
	}
}

// Start 启动gRPC服务器
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	fmt.Printf("gRPC server is running on port %s\n", s.port)
	return s.server.Serve(lis)
}

// Stop 停止gRPC服务器
func (s *Server) Stop(context.Context) error {
	s.server.GracefulStop()
	return nil
}
