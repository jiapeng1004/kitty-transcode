package grpc

import (
	"context"
	"net/url"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"gin-statistic/internal/infrastructure/auth"
)

// NewAKSKUnaryInterceptor 创建用于 AK/SK 验签的 gRPC 一元拦截器。
// lookupSK 负责根据 ak 查询 sk（例如通过 AKSKService.GetClientByAK）。
func NewAKSKUnaryInterceptor(lookupSK func(ctx context.Context, ak string) (string, error)) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if ok := verifyFromMetadata(ctx, lookupSK); !ok {
			return nil, status.Error(codes.Unauthenticated, "invalid signature")
		}
		return handler(ctx, req)
	}
}

// NewAKSKStreamInterceptor 创建用于 AK/SK 验签的 gRPC 流拦截器。
func NewAKSKStreamInterceptor(lookupSK func(ctx context.Context, ak string) (string, error)) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if ok := verifyFromMetadata(ss.Context(), lookupSK); !ok {
			return status.Error(codes.Unauthenticated, "invalid signature")
		}
		return handler(srv, ss)
	}
}

func verifyFromMetadata(ctx context.Context, lookupSK func(ctx context.Context, ak string) (string, error)) bool {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return false
	}

	vals := url.Values{}
	for k, vs := range md {
		if len(vs) == 0 {
			continue
		}
		vals.Set(k, vs[0])
	}

	return auth.VerifySignedQuery(vals, func(ak string) (string, error) { return lookupSK(ctx, ak) }) == nil
}
