package scheduler

import (
	"context"
	"log"
	"sync"
	"time"
)

// Task 定时任务
type Task struct {
	Name     string
	Interval time.Duration
	Handler  func(ctx context.Context) error
	LastRun  time.Time
}

// Scheduler 定时任务调度器
type Scheduler struct {
	tasks    []*Task
	stopChan chan struct{}
	wg       sync.WaitGroup
	running  bool
	mu       sync.Mutex
}

// NewScheduler 创建调度器
func NewScheduler() *Scheduler {
	return &Scheduler{
		tasks:    make([]*Task, 0),
		stopChan: make(chan struct{}),
	}
}

// AddTask 添加定时任务
func (s *Scheduler) AddTask(name string, interval time.Duration, handler func(ctx context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks = append(s.tasks, &Task{
		Name:     name,
		Interval: interval,
		Handler:  handler,
	})
}

// Start 启动调度器
func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	for _, task := range s.tasks {
		s.wg.Add(1)
		go s.runTask(task)
	}

	log.Printf("Scheduler started with %d tasks", len(s.tasks))
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	close(s.stopChan)
	s.wg.Wait()
	log.Println("Scheduler stopped")
}

// runTask 运行单个任务
func (s *Scheduler) runTask(task *Task) {
	defer s.wg.Done()

	ticker := time.NewTicker(task.Interval)
	defer ticker.Stop()

	// 立即执行一次
	s.executeTask(task)

	for {
		select {
		case <-ticker.C:
			s.executeTask(task)
		case <-s.stopChan:
			return
		}
	}
}

// executeTask 执行任务
func (s *Scheduler) executeTask(task *Task) {
	ctx, cancel := context.WithTimeout(context.Background(), task.Interval/2)
	defer cancel()

	start := time.Now()
	err := task.Handler(ctx)
	duration := time.Since(start)

	task.LastRun = start

	if err != nil {
		log.Printf("[Scheduler] Task '%s' failed after %v: %v", task.Name, duration, err)
	} else {
		log.Printf("[Scheduler] Task '%s' completed in %v", task.Name, duration)
	}
}

// GetTaskStatus 获取任务状态
func (s *Scheduler) GetTaskStatus() []map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := make([]map[string]interface{}, len(s.tasks))
	for i, task := range s.tasks {
		status[i] = map[string]interface{}{
			"name":     task.Name,
			"interval": task.Interval.String(),
			"last_run": task.LastRun,
		}
	}
	return status
}
