package grpc

import (
	"context"
	pb2 "gin-statistic/grpc/pb/proto"
	"gin-statistic/service/transcode"
)

type TranscodeServiceServer struct {
	transcodeAppService transcode.TranscodeService
	pb2.UnimplementedTranscodeServiceServer
}

func NewTranscodeServiceServer(transcodeAppService transcode.TranscodeService) *TranscodeServiceServer {
	return &TranscodeServiceServer{
		transcodeAppService: transcodeAppService,
	}
}

func (receiver *TranscodeServiceServer) CreateTask(ctx context.Context, req *pb2.CreateTranscodeTaskRequest) (*pb2.CreateTranscodeTaskResponse, error) {
	panic("implement me")
}
