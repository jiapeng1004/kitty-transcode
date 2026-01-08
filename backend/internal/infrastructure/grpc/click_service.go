package grpc

import (
	"context"
	"gin-statistic/internal/application/dto"
	"gin-statistic/internal/application/service"
	pb "gin-statistic/internal/infrastructure/grpc/pb/proto"
)

// ClickServiceServer 实现gRPC ClickService接口
type ClickServiceServer struct {
	clickAppService                    service.ClickApplicationService
	pb.UnimplementedClickServiceServer // 嵌入未实现的方法
}

// NewClickServiceServer 创建一个新的ClickServiceServer实例
func NewClickServiceServer(clickAppService service.ClickApplicationService) *ClickServiceServer {
	return &ClickServiceServer{
		clickAppService: clickAppService,
	}
}

// CreateClick 实现创建点击记录的gRPC方法
func (s *ClickServiceServer) CreateClick(ctx context.Context, req *pb.ClickRequest) (*pb.ClickResponse, error) {
	// 转换为应用层DTO
	dtoReq := &dto.ClickRequestDTO{
		URL:       req.Url,
		IP:        req.Ip,
		UserAgent: req.UserAgent,
		Referer:   req.Referer,
	}

	// 调用应用服务
	response, err := s.clickAppService.CreateClick(dtoReq)
	if err != nil {
		return nil, err
	}

	// 转换为gRPC响应
	return &pb.ClickResponse{
		Id:        response.ID,
		Url:       response.URL,
		Ip:        response.IP,
		UserAgent: response.UserAgent,
		Referer:   response.Referer,
		CreatedAt: response.CreatedAt.Unix(),
	}, nil
}

// GetClickCount 实现获取点击计数的gRPC方法
func (s *ClickServiceServer) GetClickCount(ctx context.Context, req *pb.ClickRequest) (*pb.ClickCountResponse, error) {
	// 调用应用服务获取计数
	countResp, err := s.clickAppService.GetClickCount()
	if err != nil {
		return nil, err
	}

	return &pb.ClickCountResponse{
		Count: countResp.Count,
	}, nil
}
