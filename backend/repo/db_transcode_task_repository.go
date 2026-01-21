package repo

import (
	"gin-statistic/entity/entity"

	"gitee.com/jiapengCode/gormify"
)

// DbTranscodeTaskRepository 基于本地文件的转码任务仓储实现
// 每个任务对应一个 JSON 文件，文件名为 {id}.json
// 适合作为轻量级存储或开发环境使用
type DbTranscodeTaskRepository struct {
	gormify.BaseRepo[entity.TranscodeTask]
}

func NewDbTranscodeTaskRepository(dbProvider gormify.DbProvider) *DbTranscodeTaskRepository {
	return &DbTranscodeTaskRepository{
		gormify.BaseRepo[entity.TranscodeTask]{
			DbProvider: dbProvider,
		},
	}
}
