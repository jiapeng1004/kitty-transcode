package grpc

import (
	"context"
	pb2 "gin-statistic/grpc/pb/proto"
	"gin-statistic/service"
)

type TranscodeServiceServer struct {
	transcodeAppService service.ITranscodeService
	pb2.UnimplementedTranscodeServiceServer
}

func NewTranscodeServiceServer(transcodeAppService service.ITranscodeService) *TranscodeServiceServer {
	return &TranscodeServiceServer{
		transcodeAppService: transcodeAppService,
	}
}

func (receiver *TranscodeServiceServer) CreateTask(ctx context.Context, req *pb2.CreateTranscodeTaskRequest) (*pb2.CreateTranscodeTaskResponse, error) {
	panic("implement me")
}
