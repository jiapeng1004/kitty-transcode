package repo

import (
	"context"
	"gin-statistic/entity"

	"gitee.com/jiapengCode/gormify"
	"gorm.io/gorm"
)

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

func (r *DbTranscodeTaskRepository) FindCouldStartPendingTasks(ctx context.Context, limit int) ([]*entity.TranscodeTask, error) {
	var tasks []*entity.TranscodeTask
	err := r.BaseRepo.DbProvider.SupportTxDB(ctx, func(ctx context.Context, tx *gorm.DB) error {
		return tx.
			Where("status = ?", entity.TaskStatusPending).
			Where("paused = ?", false).
			Where("pid IS NULL OR pid = ''").
			Order("priority DESC, created_at ASC").
			Limit(limit).
			Find(&tasks).Error
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
