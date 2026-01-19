package repo

import (
	"context"
	"gin-statistic/entity/entity"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DbClientRepository 基于本地文件的客户端仓储实现
// 每个客户端对应一个 JSON 文件，文件名为 {id}.json
// AK 索引通过遍历所有文件实现（MVP 简化版本）
type DbClientRepository struct {
	logger     *zap.Logger
	dbProvider DbProvider
}

// NewDbClientRepository 创建文件仓储实现
func NewDbClientRepository(logger *zap.Logger, dbProvider DbProvider) *DbClientRepository {
	return &DbClientRepository{
		logger:     logger,
		dbProvider: dbProvider,
	}
}

// Create 创建新客户端
func (r *DbClientRepository) Create(ctx context.Context, client *entity.Client) (err error) {
	err = r.dbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		dbResult := tx.Create(client)
		if dbResult.Error != nil {
			return dbResult.Error
		}
		affected := dbResult.RowsAffected
		if r.logger.Level().Enabled(zap.DebugLevel) {
			r.logger.Debug("create client",
				zap.String("id", client.Id),
				zap.Int64("affected", affected),
			)
		}
		return nil
	})
	return err
}

// FindByID 根据ID读取客户端
func (r *DbClientRepository) FindByID(ctx context.Context, id string) (o *entity.Client, err error) {
	o = &entity.Client{}
	err = r.dbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.First(o, "id = ?", id).Error
	})
	if err != nil {
		return nil, err
	}
	return o, err
}

// FindByAK 根据 AK 查找客户端（遍历所有文件）
func (r *DbClientRepository) FindByAK(ctx context.Context, ak string) (o *entity.Client, err error) {
	o = &entity.Client{}
	err = r.dbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.Where("ak = ?", ak).First(o).Error
	})
	if err != nil {
		return nil, err
	}
	return o, err
}

// FindAll 查找所有客户端
func (r *DbClientRepository) FindAll(ctx context.Context) (oo []*entity.Client, err error) {
	oo = make([]*entity.Client, 0)
	err = r.dbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.Find(oo).Error
	})
	if err != nil {
		return nil, err
	}
	return oo, err
}

// Delete 删除客户端
func (r *DbClientRepository) Delete(ctx context.Context, id string) (err error) {
	err = r.dbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.Delete(&entity.Client{}, "id = ?", id).Error
	})
	if err != nil {
		return err
	}
	return nil
}
