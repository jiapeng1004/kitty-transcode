package repo

import (
	"context"
	"gin-statistic/entity/entity"

	"gitee.com/jiapengCode/gormify"
)

// ClientRepository 定义客户端（AK/SK 持有者）的仓库接口
type ClientRepository interface {
	gormify.IRepo[entity.Client]
	// FindByAK 根据 AK 查找客户端（遍历所有文件）
	FindByAK(ctx context.Context, ak string) (o *entity.Client, err error)
}
