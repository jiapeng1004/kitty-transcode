package repo

import (
	"context"
	"gin-statistic/entity/entity"

	"gitee.com/jiapengCode/gormify"
	"gorm.io/gorm"
)

// DbClientRepository 基于本地文件的客户端仓储实现
// 每个客户端对应一个 JSON 文件，文件名为 {id}.json
// AK 索引通过遍历所有文件实现（MVP 简化版本）
type DbClientRepository struct {
	gormify.BaseRepo[entity.Client]
}

// NewDbClientRepository 创建文件仓储实现
func NewDbClientRepository(dbProvider gormify.DbProvider) *DbClientRepository {
	return &DbClientRepository{
		gormify.BaseRepo[entity.Client]{
			DbProvider: dbProvider,
		},
	}
}

// FindByAK 根据 AK 查找客户端（遍历所有文件）
func (r *DbClientRepository) FindByAK(ctx context.Context, ak string) (o *entity.Client, err error) {
	o = &entity.Client{}
	err = r.BaseRepo.DbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.Where("ak = ?", ak).First(o).Error
	})
	if err != nil {
		return nil, err
	}
	return o, err
}
