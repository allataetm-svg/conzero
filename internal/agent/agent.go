package agent

import (
	"context"
	"fmt"
	"sync"

	"github.com/allataetm-svg/conzero/internal/config"
)

type Agent struct {
	cfg    *config.Config
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.RWMutex
	tasks  map[string]*Task
}

type Task struct {
	ID      string
	Status  string
	Result  string
}

func New(cfg *config.Config) *Agent {
	ctx, cancel := context.WithCancel(context.Background())
	return &Agent{
		cfg:   cfg,
		ctx:   ctx,
		cancel: cancel,
		tasks: make(map[string]*Task),
	}
}

func (a *Agent) RunTask(taskID, prompt string) (string, error) {
	a.mu.Lock()
	a.tasks[taskID] = &Task{ID: taskID, Status: "running"}
	a.mu.Unlock()

	// Simulate agent work
	result := fmt.Sprintf("Agent '%s' processed: %s", a.cfg.Agent.Name, prompt)

	a.mu.Lock()
	a.tasks[taskID].Status = "completed"
	a.tasks[taskID].Result = result
	a.mu.Unlock()

	return result, nil
}

func (a *Agent) GetTaskStatus(taskID string) (*Task, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	task, ok := a.tasks[taskID]
	return task, ok
}

func (a *Agent) Stop() {
	a.cancel()
}

func (a *Agent) Name() string {
	return a.cfg.Agent.Name
}
