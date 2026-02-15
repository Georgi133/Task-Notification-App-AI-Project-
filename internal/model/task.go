package model

import "time"

const (
	// StatusUpcoming represents a task that has not yet been resolved.
	StatusUpcoming = "upcoming"

	// StatusResolved represents a task that has been completed or dismissed.
	StatusResolved = "resolved"
)

// Task represents a scheduled task with a name, execution date, and status.
type Task struct {
	ID            int64
	Name          string
	ExecutionDate time.Time
	Status        string
}
