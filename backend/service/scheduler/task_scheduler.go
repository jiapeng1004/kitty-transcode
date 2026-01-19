package scheduler

import (
	"container/heap"
	"context"
	"gin-statistic/entity/entity"
	"gin-statistic/repo"
	"sync"
	"time"

	"go.uber.org/zap"
)

// TaskExecutor 定义任务执行器接口
type TaskExecutor interface {
	Execute(taskID string)
}

// TaskScheduler 任务调度器
// 按优先级倒序→创建时间正序排队，支持手动触发
type TaskScheduler struct {
	queue       *PriorityQueue
	executor    TaskExecutor
	taskRepo    repo.TranscodeTaskRepository
	logger      *zap.Logger
	concurrency int // 最大并发数
	running     map[string]bool
	runningMu   sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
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
		queue:       NewPriorityQueue(),
		executor:    executor,
		taskRepo:    taskRepo,
		logger:      logger,
		concurrency: concurrency,
		running:     make(map[string]bool),
		ctx:         ctx,
		cancel:      cancel,
	}

	// 启动调度循环
	scheduler.wg.Add(1)
	go scheduler.scheduleLoop()

	return scheduler
}

// Enqueue 将任务加入队列
func (s *TaskScheduler) Enqueue(task *entity.TranscodeTask) {
	s.queue.Push(&TaskItem{
		ID:        task.ID,
		Priority:  task.Priority,
		CreatedAt: task.CreatedAt,
	})
	s.logger.Info("Task enqueued", zap.String("task_id", task.ID), zap.Int("priority", task.Priority))
}

// ForceExecute 强制执行任务（无视并发限制）
func (s *TaskScheduler) ForceExecute(taskID string) {
	s.runningMu.Lock()
	s.running[taskID] = true
	s.runningMu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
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
	defer s.wg.Done()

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
	// 检查当前运行任务数
	s.runningMu.RLock()
	currentRunning := len(s.running)
	s.runningMu.RUnlock()

	// 如果达到并发限制，不调度新任务
	if currentRunning >= s.concurrency {
		return
	}

	// 从队列取出优先级最高的任务
	item := s.queue.Pop().(*TaskItem)
	if item == nil {
		return
	}

	// 检查任务是否已被暂停或删除
	task, err := s.taskRepo.FindByID(item.ID)
	if err != nil {
		s.logger.Warn("Task not found in repository", zap.String("task_id", item.ID))
		return
	}

	if task.Paused {
		s.logger.Info("Task is paused, skipping", zap.String("task_id", item.ID))
		// 暂停的任务重新放回队列末尾
		s.Enqueue(task)
		return
	}

	// 标记为运行中
	s.runningMu.Lock()
	s.running[item.ID] = true
	s.runningMu.Unlock()

	// 启动任务执行
	s.wg.Add(1)
	go func(taskID string) {
		defer s.wg.Done()
		defer func() {
			s.runningMu.Lock()
			delete(s.running, taskID)
			s.runningMu.Unlock()
		}()

		s.logger.Info("Executing scheduled task", zap.String("task_id", taskID))
		s.executor.Execute(taskID)
	}(item.ID)
}

// Stop 停止调度器
func (s *TaskScheduler) Stop() {
	s.cancel()
	s.wg.Wait()
	s.logger.Info("Task scheduler stopped")
}

// GetRunningCount 获取当前运行任务数
func (s *TaskScheduler) GetRunningCount() int {
	s.runningMu.RLock()
	defer s.runningMu.RUnlock()
	return len(s.running)
}

// TaskItem 队列中的任务项
type TaskItem struct {
	ID        string
	Priority  int
	CreatedAt time.Time
	index     int
}

// PriorityQueue 优先级队列（最大堆）
type PriorityQueue struct {
	items []*TaskItem
	mu    sync.Mutex
}

func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{
		items: make([]*TaskItem, 0),
	}
	heap.Init(pq)
	return pq
}

func (pq *PriorityQueue) Len() int { return len(pq.items) }

func (pq *PriorityQueue) Less(i, j int) bool {
	// 优先级高的在前（倒序）
	if pq.items[i].Priority != pq.items[j].Priority {
		return pq.items[i].Priority > pq.items[j].Priority
	}
	// 优先级相同，创建时间早的在前（正序）
	return pq.items[i].CreatedAt.Before(pq.items[j].CreatedAt)
}

func (pq *PriorityQueue) Swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	pq.items[i].index = i
	pq.items[j].index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(pq.items)
	item := x.(*TaskItem)
	item.index = n
	pq.items = append(pq.items, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := pq.items
	n := len(old)
	if n == 0 {
		return nil
	}
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	pq.items = old[0 : n-1]
	return item
}

// PushSafe 线程安全地添加任务
func (pq *PriorityQueue) PushSafe(item *TaskItem) {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	heap.Push(pq, item)
}

// PopSafe 线程安全地取出任务
func (pq *PriorityQueue) PopSafe() *TaskItem {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if pq.Len() == 0 {
		return nil
	}
	return heap.Pop(pq).(*TaskItem)
}
