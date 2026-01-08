package service

//go:generate mockgen -source=transcode_application_service.go -destination=mock/transcode_application_service_mock.go -package=mock

import (
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"gin-statistic/internal/application/dto"
	"gin-statistic/internal/domain/entity"
	domainservice "gin-statistic/internal/domain/service"
)

// TranscodeApplicationService 定义转码任务应用服务接口
type TranscodeApplicationService interface {
	CreateTask(req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error)
	GetTaskByID(id string) (*dto.TranscodeTaskResponse, error)
	ListTasks() ([]*dto.TranscodeTaskResponse, error)
	DeleteTask(id string) error
	PauseTask(id string) error
	ResumeTask(id string) error
	UpdatePriority(id string, priority int) error
	RunTask(taskID string)
}

// TranscodeApplicationServiceImpl 是 TranscodeApplicationService 的实现
type TranscodeApplicationServiceImpl struct {
	TaskRepo      entity.TranscodeTaskRepository
	DomainService domainservice.TranscodeDomainService
	Localizer     SourceLocalizer
	Executor      TranscodeExecutor
	Notifier      TaskNotifier
	Logger        *zap.Logger
}

// NewTranscodeApplicationService 创建新的应用服务实例
func NewTranscodeApplicationService(taskRepo entity.TranscodeTaskRepository, domainService domainservice.TranscodeDomainService, localizer SourceLocalizer, executor TranscodeExecutor, notifier TaskNotifier, log *zap.Logger) *TranscodeApplicationServiceImpl {
	return &TranscodeApplicationServiceImpl{
		TaskRepo:      taskRepo,
		DomainService: domainService,
		Localizer:     localizer,
		Executor:      executor,
		Notifier:      notifier,
		Logger:        log,
	}
}

// CreateTask 创建转码任务
func (s *TranscodeApplicationServiceImpl) CreateTask(req *dto.CreateTranscodeTaskRequest) (*dto.CreateTranscodeTaskResponse, error) {
	id := uuid.NewString()
	sourceType := detectSourceType(req.Source)
	task := entity.NewTranscodeTask(id, req.Source, sourceType, req.CallbackURL, req.OutputPreset, req.VideoWidth, req.VideoHeight, req.VideoBitrate, req.AudioBitrate, req.Priority)

	if err := s.TaskRepo.Save(task); err != nil {
		return nil, err
	}

	// 异步执行转码任务
	go s.RunTask(id)

	return &dto.CreateTranscodeTaskResponse{TaskID: id}, nil
}

// GetTaskByID 根据ID获取任务
func (s *TranscodeApplicationServiceImpl) GetTaskByID(id string) (*dto.TranscodeTaskResponse, error) {
	task, err := s.TaskRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &dto.TranscodeTaskResponse{
		ID:            task.ID,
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
func (s *TranscodeApplicationServiceImpl) RunTask(taskID string) {
	s.Logger.Info("Starting transcode task", zap.String("task_id", taskID))

	task, err := s.TaskRepo.FindByID(taskID)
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
	task.UpdatedAt = time.Now()
	_ = s.TaskRepo.Update(task)
	_ = s.Notifier.NotifyProgress(task)

	// 本地化输入源
	localPath, err := s.Localizer.Localize(task.Source, task.SourceType)
	if err != nil {
		s.Logger.Error("Failed to localize source", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = time.Now()
		_ = s.TaskRepo.Update(task)
		_ = s.Notifier.NotifyResult(task)
		return
	}

	// 调用 FFmpeg 执行转码
	outputRelPath, outputURL, err := s.Executor.TranscodeWithProgress(task, localPath, func(progress float64) {
		task.Progress = progress
		task.UpdatedAt = time.Now()
		_ = s.TaskRepo.Update(task)
		_ = s.Notifier.NotifyProgress(task)
	})
	if err != nil {
		s.Logger.Error("Transcode failed", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = time.Now()
		_ = s.TaskRepo.Update(task)
		_ = s.Notifier.NotifyResult(task)
		return
	}

	task.Status = entity.TaskStatusSuccess
	task.OutputRelPath = outputRelPath
	task.OutputURL = outputURL
	task.Progress = 100
	task.UpdatedAt = time.Now()
	_ = s.TaskRepo.Update(task)
	_ = s.Notifier.NotifyResult(task)

	s.Logger.Info("Transcode task completed", zap.String("task_id", taskID))
}

// ListTasks 列出所有任务
func (s *TranscodeApplicationServiceImpl) ListTasks() ([]*dto.TranscodeTaskResponse, error) {
	tasks, err := s.TaskRepo.FindAll()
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
func (s *TranscodeApplicationServiceImpl) DeleteTask(id string) error {
	return s.TaskRepo.Delete(id)
}

// PauseTask 暂停任务
func (s *TranscodeApplicationServiceImpl) PauseTask(id string) error {
	task, err := s.TaskRepo.FindByID(id)
	if err != nil {
		return err
	}

	if err := task.Pause(); err != nil {
		return err
	}

	return s.TaskRepo.Update(task)
}

// ResumeTask 恢复任务
func (s *TranscodeApplicationServiceImpl) ResumeTask(id string) error {
	task, err := s.TaskRepo.FindByID(id)
	if err != nil {
		return err
	}

	if err := task.Resume(); err != nil {
		return err
	}

	return s.TaskRepo.Update(task)
}

// UpdatePriority 更新任务优先级
func (s *TranscodeApplicationServiceImpl) UpdatePriority(id string, priority int) error {
	task, err := s.TaskRepo.FindByID(id)
	if err != nil {
		return err
	}

	task.SetPriority(priority)
	return s.TaskRepo.Update(task)
}

// detectSourceType 简单判断是否为URL
func detectSourceType(src string) string {
	if len(src) >= 7 && (src[:7] == "http://" || src[:8] == "https://") {
		return "URL"
	}
	return "RELATIVE_PATH"
}
