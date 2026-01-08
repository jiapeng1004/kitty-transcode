package service

import (
	"errors"

	"gin-statistic/internal/domain/entity"
)

// AKSKService 定义 AK/SK 管理与查询能力
// 负责为调用方生成、查询和删除凭证，并为验签提供 SK 查询能力。
type AKSKService interface {
	CreateClient(ak, sk string) (*entity.Client, error)
	GetClientByAK(ak string) (*entity.Client, error)
	DeleteClient(id string) error
	ListClients() ([]*entity.Client, error)
}

type AKSKServiceImpl struct {
	repo entity.ClientRepository
}

func NewAKSKService(repo entity.ClientRepository) *AKSKServiceImpl {
	return &AKSKServiceImpl{repo: repo}
}

func (s *AKSKServiceImpl) CreateClient(ak, sk string) (*entity.Client, error) {
	// 先确客户端不存在
	if _, err := s.repo.FindByAK(ak); err == nil {
		return nil, errors.New("client already exists")
	}
	if ak == "" || sk == "" {
		return nil, errors.New("ak and sk must not be empty")
	}
	client, err := entity.NewClient(ak, sk)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(client); err != nil {
		return nil, err
	}
	return client, nil
}

func (s *AKSKServiceImpl) GetClientByAK(ak string) (*entity.Client, error) {
	return s.repo.FindByAK(ak)
}

func (s *AKSKServiceImpl) DeleteClient(id string) error {
	return s.repo.Delete(id)
}

func (s *AKSKServiceImpl) ListClients() ([]*entity.Client, error) {
	return s.repo.FindAll()
}
