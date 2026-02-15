package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"task_notifier/internal/model"
	"task_notifier/internal/storage"
)

const checkInterval = 30 * time.Second

// OnTaskDueFunc is called when a task's execution time has been reached.
type OnTaskDueFunc func(task model.Task)

// Monitor watches upcoming tasks and fires a callback when they become due.
type Monitor struct {
	repo      *storage.TaskRepository
	onTaskDue OnTaskDueFunc

	// activePopups tracks task IDs that currently have an open popup,
	// preventing duplicate notifications.
	activePopups sync.Map
}

// NewMonitor creates a Monitor that will query the repository and invoke
// onTaskDue for each newly-due task.
func NewMonitor(repo *storage.TaskRepository, onTaskDue OnTaskDueFunc) *Monitor {
	return &Monitor{
		repo:      repo,
		onTaskDue: onTaskDue,
	}
}

// Start begins the background monitoring loop. It blocks until ctx is cancelled.
func (m *Monitor) Start(ctx context.Context) {
	// Run an immediate check on startup.
	m.check()

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.check()
		}
	}
}

// MarkPopupActive records that a popup is currently showing for the given task.
func (m *Monitor) MarkPopupActive(taskID int64) {
	m.activePopups.Store(taskID, true)
}

// MarkPopupDismissed removes a task from the active-popup set.
func (m *Monitor) MarkPopupDismissed(taskID int64) {
	m.activePopups.Delete(taskID)
}

// check queries for due tasks and fires the callback for any that don't
// already have an active popup.
func (m *Monitor) check() {
	tasks, err := m.repo.GetDueTasks(time.Now())
	if err != nil {
		log.Printf("scheduler: error fetching due tasks: %v", err)
		return
	}

	for _, t := range tasks {
		if _, active := m.activePopups.Load(t.ID); active {
			continue
		}
		m.MarkPopupActive(t.ID)
		task := t // capture loop variable
		m.onTaskDue(task)
	}
}
