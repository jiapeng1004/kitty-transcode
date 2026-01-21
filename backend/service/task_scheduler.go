package service

import (
	"context"
	"gin-statistic/entity"
	"gin-statistic/repo"
	"sync"
	"time"

	"go.uber.org/zap"
)

type TaskExecutor interface {
	Execute(taskID string)
}

type TranscodeServiceExecutor struct {
	taskRepo  repo.TranscodeTaskRepository
	localizer SourceLocalizer
	executor  TranscodeExecutor
	notifier  TaskNotifier
	logger    *zap.Logger
}

func NewTranscodeServiceExecutor(
	taskRepo repo.TranscodeTaskRepository,
	localizer SourceLocalizer,
	executor TranscodeExecutor,
	notifier TaskNotifier,
	logger *zap.Logger,
) *TranscodeServiceExecutor {
	return &TranscodeServiceExecutor{
		taskRepo:  taskRepo,
		localizer: localizer,
		executor:  executor,
		notifier:  notifier,
		logger:    logger,
	}
}

func (e *TranscodeServiceExecutor) Execute(taskID string) {
	ctx := context.Background()
	e.logger.Info("Starting transcode task", zap.String("task_id", taskID))

	task, err := e.taskRepo.GetById(ctx, taskID)
	if err != nil {
		e.logger.Error("Failed to load transcode task", zap.String("task_id", taskID), zap.Error(err))
		return
	}

	if task.Paused {
		e.logger.Info("Task is paused, skipping", zap.String("task_id", taskID))
		return
	}

	if task.Status != entity.TaskStatusPending {
		e.logger.Warn("Task cannot start, current status is not pending", zap.String("task_id", taskID), zap.String("status", string(task.Status)))
		return
	}

	task.Status = entity.TaskStatusRunning
	task.Progress = 0
	now := time.Now()
	task.UpdatedAt = &now
	_ = e.taskRepo.UpdateById(ctx, task)
	_ = e.notifier.NotifyProgress(task)

	localPath, err := e.localizer.Localize(task.Source, task.SourceType)
	if err != nil {
		e.logger.Error("Failed to localize source", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = &now
		_ = e.taskRepo.UpdateById(ctx, task)
		_ = e.notifier.NotifyResult(task)
		return
	}

	outputRelPath, err := e.executor.TranscodeWithProgress(task, localPath, func(progress float64) {
		task.Progress = progress
		task.UpdatedAt = &now
		_ = e.taskRepo.UpdateById(ctx, task)
		_ = e.notifier.NotifyProgress(task)
	})
	if err != nil {
		e.logger.Error("Transcode failed", zap.String("task_id", taskID), zap.Error(err))
		task.Status = entity.TaskStatusFailed
		task.ErrorMessage = err.Error()
		task.UpdatedAt = &now
		_ = e.taskRepo.UpdateById(ctx, task)
		_ = e.notifier.NotifyResult(task)
		return
	}

	task.Status = entity.TaskStatusSuccess
	task.OutputRelPath = outputRelPath
	task.Progress = 100
	task.UpdatedAt = &now
	_ = e.taskRepo.UpdateById(ctx, task)
	_ = e.notifier.NotifyResult(task)

	e.logger.Info("Transcode task completed", zap.String("task_id", taskID))
}

type TaskScheduler struct {
	executor    TaskExecutor
	taskRepo    repo.TranscodeTaskRepository
	logger      *zap.Logger
	concurrency int
	running     map[string]bool
	runningMu   sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewTaskScheduler 创建任务调度器
func NewTaskScheduler(
	executor TaskExecutor,
	taskRepo repo.TranscodeTaskRepository,
	logger *zap.Logger,
	concurrency int,
) *TaskScheduler {
	ctx, cancel := context.WithCancel(context.Background())

	scheduler := &TaskScheduler{
		executor:    executor,
		taskRepo:    taskRepo,
		logger:      logger,
		concurrency: concurrency,
		running:     make(map[string]bool),
		ctx:         ctx,
		cancel:      cancel,
	}

	go scheduler.scheduleLoop()

	return scheduler
}

// ForceExecute 强制执行任务（无视并发限制）
func (s *TaskScheduler) ForceExecute(taskID string) {
	s.runningMu.Lock()
	if s.running[taskID] {
		s.runningMu.Unlock()
		return
	}
	s.running[taskID] = true
	s.runningMu.Unlock()

	go func() {
		defer func() {
			s.runningMu.Lock()
			delete(s.running, taskID)
			s.runningMu.Unlock()
		}()

		s.logger.Info("Force executing task", zap.String("task_id", taskID))
		s.executor.Execute(taskID)
	}()
}

// scheduleLoop 调度循环
func (s *TaskScheduler) scheduleLoop() {

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.trySchedule()
		}
	}
}

// trySchedule 尝试调度任务
func (s *TaskScheduler) trySchedule() {
	s.runningMu.RLock()
	currentRunning := len(s.running)
	s.runningMu.RUnlock()

	if currentRunning >= s.concurrency {
		return
	}

	tasks, err := s.taskRepo.FindCouldStartPendingTasks(context.Background(), s.concurrency-currentRunning)
	if err != nil {
		s.logger.Error("Failed to fetch pending tasks", zap.Error(err))
		return
	}

	for _, task := range tasks {
		s.runningMu.RLock()
		if s.running[task.ID] {
			s.runningMu.RUnlock()
			continue
		}
		s.runningMu.RUnlock()

		s.runningMu.Lock()
		if s.running[task.ID] {
			s.runningMu.Unlock()
			continue
		}
		s.running[task.ID] = true
		s.runningMu.Unlock()

		go func(taskID string) {
			defer func() {
				s.runningMu.Lock()
				delete(s.running, taskID)
				s.runningMu.Unlock()
			}()

			s.logger.Info("Executing scheduled task", zap.String("task_id", taskID))
			s.executor.Execute(taskID)
		}(task.ID)
	}
}

// Stop 停止调度器
func (s *TaskScheduler) Stop() {
	s.cancel()
	s.logger.Info("Task scheduler stopped")
}

// GetRunningCount 获取当前运行任务数
func (s *TaskScheduler) GetRunningCount() int {
	s.runningMu.RLock()
	defer s.runningMu.RUnlock()
	return len(s.running)
}
