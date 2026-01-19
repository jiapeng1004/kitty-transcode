package repo

import (
	"context"
	"gin-statistic/entity/entity"
)

// ClientRepository 定义客户端（AK/SK 持有者）的仓库接口
type ClientRepository interface {
	// Create 创建客户端
	Create(ctx context.Context, client *entity.Client) error
	// FindByID 根据ID查找客户端
	FindByID(ctx context.Context, id string) (*entity.Client, error)
	// FindByAK 根据 AK 查找客户端
	FindByAK(ctx context.Context, ak string) (*entity.Client, error)
	// FindAll 查找所有客户端
	FindAll(ctx context.Context) ([]*entity.Client, error)
	// Delete 删除客户端
	Delete(ctx context.Context, id string) error
}
