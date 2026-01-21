package transcode

//go:generate mockgen -source=transcode_application_service.go -destination=mock/transcode_application_service_mock.go -package=mock

import (
	"context"
	"gin-statistic/entity/entity"
	domainservice "gin-statistic/entity/service"
	"gin-statistic/repo"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"gin-statistic/dto"
)

// TranscodeService 定义转码任务应用服务接口
type TranscodeService interface {
	CreateTask(ctx context.Context, req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error)
	GetTaskByID(ctx context.Context, id string) (*dto.TranscodeTaskResponse, error)
	ListTasks(ctx context.Context) ([]*dto.TranscodeTaskResponse, error)
	DeleteTask(ctx context.Context, id string) error
	PauseTask(ctx context.Context, id string) error
	ResumeTask(ctx context.Context, id string) error
	UpdatePriority(ctx context.Context, id string, priority int) error
	RunTask(ctx context.Context, taskID string)
}

// TranscodeServiceImpl 是 TranscodeService 的实现
type TranscodeServiceImpl struct {
	TaskRepo      repo.TranscodeTaskRepository
	DomainService domainservice.TranscodeDomainService
	Localizer     SourceLocalizer
	Executor      TranscodeExecutor
	Notifier      TaskNotifier
	Logger        *zap.Logger
}

// NewTranscodeService 创建新的应用服务实例
func NewTranscodeService(taskRepo repo.TranscodeTaskRepository, domainService domainservice.TranscodeDomainService, localizer SourceLocalizer, executor TranscodeExecutor, notifier TaskNotifier, log *zap.Logger) *TranscodeServiceImpl {
	return &TranscodeServiceImpl{
		TaskRepo:      taskRepo,
		DomainService: domainService,
		Localizer:     localizer,
		Executor:      executor,
		Notifier:      notifier,
		Logger:        log,
	}
}

// CreateTask 创建转码任务
func (s *TranscodeServiceImpl) CreateTask(ctx context.Context, req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error) {
	id := uuid.NewString()
	sourceType := detectSourceType(req.Source)
	task := entity.NewTranscodeTask(id, req.Source, sourceType, req.CallbackURL, req.OutputPreset, req.VideoWidth, req.VideoHeight, req.VideoBitrate, req.AudioBitrate, req.Priority)

	if err := s.TaskRepo.Save(ctx, task); err != nil {
		return nil, err
	}

	// 异步执行转码任务
	go s.RunTask(ctx, id)

	return &dto.CreateTranscodeTaskResponse{TaskID: id}, nil
}

// GetTaskByID 根据ID获取任务
func (s *TranscodeServiceImpl) GetTaskByID(ctx context.Context, id string) (*dto.TranscodeTaskResponse, error) {
	task, err := s.TaskRepo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.TranscodeTaskResponse{
		ID:            task.Id,
		Source:        task.Source,
		SourceType:    task.SourceType,
		OutputRelPath: task.OutputRelPath,
		OutputURL:     task.OutputURL,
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
func (s *TranscodeServiceImpl) RunTask(ctx context.Context, taskID string) {
	s.Logger.Info("Starting transcode task", zap.String("task_id", taskID))

	task, err := s.TaskRepo.GetById(ctx, taskID)
	if err != nil {
		s.Logger.Error("Failed to load transcode task", zap.String("task_id", taskID), zap.Error(err))
		return
	}

	if err := s.DomainService.CanStart(task); err != nil {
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
	outputRelPath, outputURL, err := s.Executor.TranscodeWithProgress(task, localPath, func(progress float64) {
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
	task.OutputURL = outputURL
	task.Progress = 100
	task.UpdatedAt = &now
	_ = s.TaskRepo.UpdateById(ctx, task)
	_ = s.Notifier.NotifyResult(task)

	s.Logger.Info("Transcode task completed", zap.String("task_id", taskID))
}

// ListTasks 列出所有任务
func (s *TranscodeServiceImpl) ListTasks(ctx context.Context) ([]*dto.TranscodeTaskResponse, error) {
	tasks, err := s.TaskRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*dto.TranscodeTaskResponse, len(tasks))
	for i, task := range tasks {
		result[i] = &dto.TranscodeTaskResponse{
			ID:            task.Id,
			Source:        task.Source,
			SourceType:    task.SourceType,
			OutputRelPath: task.OutputRelPath,
			OutputURL:     task.OutputURL,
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
func (s *TranscodeServiceImpl) DeleteTask(ctx context.Context, id string) error {
	return s.TaskRepo.DeleteById(ctx, id)
}

// PauseTask 暂停任务
func (s *TranscodeServiceImpl) PauseTask(ctx context.Context, id string) error {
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
func (s *TranscodeServiceImpl) ResumeTask(ctx context.Context, id string) error {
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
func (s *TranscodeServiceImpl) UpdatePriority(ctx context.Context, id string, priority int) error {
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
