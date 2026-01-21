package service

//go:generate mockgen -source=transcode_application_service.go -destination=mock/transcode_application_service_mock.go -package=mock

import (
	"context"
	"errors"
	"gin-statistic/entity"
	"gin-statistic/repo"
	"time"

	"gitee.com/jiapengCode/gormify"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"gin-statistic/dto"
)

// ITranscodeService 定义转码任务应用服务接口
type ITranscodeService interface {
	CreateTask(ctx context.Context, req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error)
	GetTaskByID(ctx context.Context, id string) (*dto.TranscodeTaskResponse, error)
	ListTasks(ctx context.Context) ([]*dto.TranscodeTaskResponse, error)
	DeleteTask(ctx context.Context, id string) error
	PauseTask(ctx context.Context, id string) error
	ResumeTask(ctx context.Context, id string) error
	UpdatePriority(ctx context.Context, id string, priority int) error
	RunTask(ctx context.Context, taskID string)
}

// OTranscodeService 是 ITranscodeService 的实现
type OTranscodeService struct {
	TaskRepo   repo.TranscodeTaskRepository
	Localizer  SourceLocalizer
	Executor   TranscodeExecutor
	Notifier   TaskNotifier
	Logger     *zap.Logger
	dbProvider gormify.DbProvider
}

func NewTranscodeService(taskRepo repo.TranscodeTaskRepository, localizer SourceLocalizer, executor TranscodeExecutor, notifier TaskNotifier, log *zap.Logger, dbProvider gormify.DbProvider) *OTranscodeService {
	return &OTranscodeService{
		TaskRepo:   taskRepo,
		Localizer:  localizer,
		Executor:   executor,
		Notifier:   notifier,
		Logger:     log,
		dbProvider: dbProvider,
	}
}

// CreateTask 创建转码任务
func (s *OTranscodeService) CreateTask(ctx context.Context, req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error) {
	id := uuid.NewString()
	sourceType := detectSourceType(req.Source)
	formats := req.Formats
	// 如果没有指定格式，默认使用 HLS 格式
	if len(formats) == 0 {
		return nil, errors.New("at least one format is required")
	}
	// 主任务
	task := &entity.TranscodeTask{}
	// 设置主任务属性
	task.ID = id
	task.Source = req.Source
	task.SourceType = sourceType
	task.CallbackURL = req.CallbackURL
	task.OutputPreset = req.OutputPreset
	task.Priority = req.Priority
	task.Status = entity.TaskStatusPending
	err := s.dbProvider.RequireTxDb(ctx, func(ctx context.Context, tx *gorm.DB) error {
		if err := s.TaskRepo.Save(ctx, task); err != nil {
			return err
		}
		// 创建子任务
		for _, format := range formats {
			subTask := &entity.TranscodeTask{
				Pid:          id,
				Source:       req.Source,
				SourceType:   sourceType,
				CallbackURL:  req.CallbackURL,
				OutputPreset: req.OutputPreset,
				VideoWidth:   format.VideoWidth,
				VideoHeight:  format.VideoHeight,
				VideoBitrate: format.VideoBitrate,
				AudioBitrate: format.AudioBitrate,
				Priority:     req.Priority,
				Status:       entity.TaskStatusPending,
			}
			if err := s.TaskRepo.Save(ctx, subTask); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &dto.CreateTranscodeTaskResponse{TaskID: id}, nil
}

// GetTaskByID 根据ID获取任务
func (s *OTranscodeService) GetTaskByID(ctx context.Context, id string) (*dto.TranscodeTaskResponse, error) {
	task, err := s.TaskRepo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.TranscodeTaskResponse{
		ID:            task.ID,
		Source:        task.Source,
		SourceType:    task.SourceType,
		OutputRelPath: task.OutputRelPath,
		CallbackURL:   task.CallbackURL,
		OutputPreset:  task.OutputPreset,
		VideoWidth:    task.VideoWidth,
		VideoHeight:   task.VideoHeight,
		VideoBitrate:  task.VideoBitrate,
		AudioBitrate:  task.AudioBitrate,
		Priority:      task.Priority,
		Paused:        task.Paused,
		Status:        string(task.Status),
		Progress:      task.Progress,
		ErrorMessage:  task.ErrorMessage,
		CreatedAt:     task.CreatedAt,
		UpdatedAt:     task.UpdatedAt,
	}, nil
}

// RunTask 执行具体的转码流程
func (s *OTranscodeService) RunTask(ctx context.Context, taskID string) {
	s.Logger.Info("Starting transcode task", zap.String("task_id", taskID))

	task, err := s.TaskRepo.GetById(ctx, taskID)
	if err != nil {
		s.Logger.Error("Failed to load transcode task", zap.String("task_id", taskID), zap.Error(err))
		return
	}

	if err := s.CanStart(task); err != nil {
		s.Logger.Warn("Transcode task cannot start", zap.String("task_id", taskID), zap.Error(err))
		return
	}

	task.Status = entity.TaskStatusRunning
	task.Progress = 0
	now := time.Now()
	task.UpdatedAt = &now
	_ = s.TaskRepo.UpdateById(ctx, task)
	_ = s.Notifier.NotifyProgress(task)

	// 本地化输入源
	localPath, err := s.Localizer.Localize(task.Source, task.SourceType)
	if err != nil {
		s.Logger.Error("Failed to localize source", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = &now
		_ = s.TaskRepo.UpdateById(ctx, task)
		_ = s.Notifier.NotifyResult(task)
		return
	}

	// 调用 FFmpeg 执行转码
	outputRelPath, err := s.Executor.TranscodeWithProgress(task, localPath, func(progress float64) {
		task.Progress = progress
		task.UpdatedAt = &now
		_ = s.TaskRepo.UpdateById(ctx, task)
		_ = s.Notifier.NotifyProgress(task)
	})
	if err != nil {
		s.Logger.Error("Transcode failed", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = &now
		_ = s.TaskRepo.UpdateById(ctx, task)
		_ = s.Notifier.NotifyResult(task)
		return
	}

	task.Status = entity.TaskStatusSuccess
	task.OutputRelPath = outputRelPath
	task.Progress = 100
	task.UpdatedAt = &now
	_ = s.TaskRepo.UpdateById(ctx, task)
	_ = s.Notifier.NotifyResult(task)

	s.Logger.Info("Transcode task completed", zap.String("task_id", taskID))
}

// ListTasks 列出所有任务
func (s *OTranscodeService) ListTasks(ctx context.Context) ([]*dto.TranscodeTaskResponse, error) {
	tasks, err := s.TaskRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*dto.TranscodeTaskResponse, len(tasks))
	for i, task := range tasks {
		result[i] = &dto.TranscodeTaskResponse{
			ID:            task.ID,
			Source:        task.Source,
			SourceType:    task.SourceType,
			OutputRelPath: task.OutputRelPath,
			CallbackURL:   task.CallbackURL,
			OutputPreset:  task.OutputPreset,
			VideoWidth:    task.VideoWidth,
			VideoHeight:   task.VideoHeight,
			VideoBitrate:  task.VideoBitrate,
			AudioBitrate:  task.AudioBitrate,
			Priority:      task.Priority,
			Paused:        task.Paused,
			Status:        string(task.Status),
			Progress:      task.Progress,
			ErrorMessage:  task.ErrorMessage,
			CreatedAt:     task.CreatedAt,
			UpdatedAt:     task.UpdatedAt,
		}
	}

	return result, nil
}

// DeleteTask 删除任务
func (s *OTranscodeService) DeleteTask(ctx context.Context, id string) error {
	return s.TaskRepo.DeleteById(ctx, id)
}

// PauseTask 暂停任务
func (s *OTranscodeService) PauseTask(ctx context.Context, id string) error {
	task, err := s.TaskRepo.GetById(ctx, id)
	if err != nil {
		return err
	}

	if err := task.Pause(); err != nil {
		return err
	}

	return s.TaskRepo.UpdateById(ctx, task)
}

// ResumeTask 恢复任务
func (s *OTranscodeService) ResumeTask(ctx context.Context, id string) error {
	task, err := s.TaskRepo.GetById(ctx, id)
	if err != nil {
		return err
	}

	if err := task.Resume(); err != nil {
		return err
	}

	return s.TaskRepo.UpdateById(ctx, task)
}

// UpdatePriority 更新任务优先级
func (s *OTranscodeService) UpdatePriority(ctx context.Context, id string, priority int) error {
	task, err := s.TaskRepo.GetById(ctx, id)
	if err != nil {
		return err
	}

	task.SetPriority(priority)
	return s.TaskRepo.UpdateById(ctx, task)
}

// detectSourceType 简单判断是否为URL
func detectSourceType(src string) string {
	if len(src) >= 7 && (src[:7] == "http://" || src[:8] == "https://") {
		return "URL"
	}
	return "RELATIVE_PATH"
}

// CanStart 校验任务是否可以开始执行
func (s *OTranscodeService) CanStart(task *entity.TranscodeTask) error {
	switch task.Status {
	case entity.TaskStatusPending:
		return nil
	case entity.TaskStatusRunning:
		return errors.New("transcode task is already running")
	case entity.TaskStatusSuccess:
		return errors.New("transcode task has already succeeded")
	case entity.TaskStatusFailed:
		return errors.New("transcode task has already failed")
	case entity.TaskStatusCanceled:
		return errors.New("transcode task has been canceled")
	default:
		return errors.New("unknown transcode task status")
	}
}
