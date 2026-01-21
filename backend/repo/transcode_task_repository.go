package repo

import (
	"context"
	"gin-statistic/entity"

	"gitee.com/jiapengCode/gormify"
)

type TranscodeTaskRepository interface {
	gormify.IRepo[entity.TranscodeTask]
	FindCouldStartPendingTasks(ctx context.Context, limit int) ([]*entity.TranscodeTask, error)
}
