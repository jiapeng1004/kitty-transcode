package aksk

import (
	"context"
	"errors"
	"gin-statistic/entity/entity"
	"gin-statistic/repo"
)

// AKSKService 定义 AK/SK 管理与查询能力
// 负责为调用方生成、查询和删除凭证，并为验签提供 SK 查询能力。
type AKSKService interface {
	CreateClient(ctx context.Context, ak, sk string) (*entity.Client, error)
	GetClientByAK(ctx context.Context, ak string) (*entity.Client, error)
	DeleteClient(ctx context.Context, id string) error
	ListClients(ctx context.Context) ([]*entity.Client, error)
}

type AKSKServiceImpl struct {
	repo repo.ClientRepository
}

func NewAKSKService(repo repo.ClientRepository) *AKSKServiceImpl {
	return &AKSKServiceImpl{repo: repo}
}

func (s *AKSKServiceImpl) CreateClient(ctx context.Context, ak, sk string) (*entity.Client, error) {
	// 先确客户端不存在
	if _, err := s.repo.FindByAK(ctx, ak); err == nil {
		return nil, errors.New("client already exists")
	}
	if ak == "" || sk == "" {
		return nil, errors.New("ak and sk must not be empty")
	}
	client, err := entity.NewClient(ak, sk)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, client); err != nil {
		return nil, err
	}
	return client, nil
}

func (s *AKSKServiceImpl) GetClientByAK(ctx context.Context, ak string) (*entity.Client, error) {
	return s.repo.FindByAK(ctx, ak)
}

func (s *AKSKServiceImpl) DeleteClient(ctx context.Context, id string) error {
	return s.repo.DeleteById(ctx, id)
}

func (s *AKSKServiceImpl) ListClients(ctx context.Context) ([]*entity.Client, error) {
	return s.repo.FindAll(ctx)
}
