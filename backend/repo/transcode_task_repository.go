package repo

import "gin-statistic/entity/entity"

//go:generate mockgen -source=transcode_task_repository.go -destination=mock/transcode_task_repository_mock.go -package=mock

// TranscodeTaskRepository 定义转码任务仓储接口
// 实现可以基于 MySQL / SQLite / 本地文件等多种存储
// 通过依赖注入选择具体实现
//
// 由于任务生命周期较长，通常需要支持更新状态和进度
// Save 用于创建新任务，Update 用于更新状态、进度、结果等
// FindByID 用于查询任务详情
type TranscodeTaskRepository interface {
	Save(task *entity.TranscodeTask) error
	FindByID(id string) (*entity.TranscodeTask, error)
	FindAll() ([]*entity.TranscodeTask, error)
	Update(task *entity.TranscodeTask) error
	Delete(id string) error
}
