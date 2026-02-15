package storage

import (
	"database/sql"
	"fmt"
	"time"

	"task_notifier/internal/model"
)

// TaskRepository provides CRUD operations for tasks stored in SQLite.
type TaskRepository struct {
	db *sql.DB
}

// NewTaskRepository creates a new TaskRepository backed by the given database.
func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create inserts a new task with status "upcoming" and returns its ID.
func (r *TaskRepository) Create(name string, executionDate time.Time) (int64, error) {
	const query = `INSERT INTO tasks (name, execution_date, status) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, name, executionDate.Format(time.RFC3339), model.StatusUpcoming)
	if err != nil {
		return 0, fmt.Errorf("insert task: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}
	return id, nil
}

// GetUpcoming returns all tasks with status "upcoming", ordered by execution date.
func (r *TaskRepository) GetUpcoming() ([]model.Task, error) {
	const query = `SELECT id, name, execution_date, status FROM tasks WHERE status = ? ORDER BY execution_date ASC`
	return r.queryTasks(query, model.StatusUpcoming)
}

// GetResolved returns all tasks with status "resolved", ordered by execution date descending.
func (r *TaskRepository) GetResolved() ([]model.Task, error) {
	const query = `SELECT id, name, execution_date, status FROM tasks WHERE status = ? ORDER BY execution_date DESC`
	return r.queryTasks(query, model.StatusResolved)
}

// GetDueTasks returns upcoming tasks whose execution date is at or before the given time.
func (r *TaskRepository) GetDueTasks(now time.Time) ([]model.Task, error) {
	const query = `SELECT id, name, execution_date, status FROM tasks WHERE status = ? AND execution_date <= ? ORDER BY execution_date ASC`
	return r.queryTasks(query, model.StatusUpcoming, now.Format(time.RFC3339))
}

// Resolve sets the status of the given task to "resolved".
func (r *TaskRepository) Resolve(id int64) error {
	const query = `UPDATE tasks SET status = ? WHERE id = ?`
	_, err := r.db.Exec(query, model.StatusResolved, id)
	if err != nil {
		return fmt.Errorf("resolve task %d: %w", id, err)
	}
	return nil
}

// Reschedule updates the execution date of the given task and ensures its status is "upcoming".
func (r *TaskRepository) Reschedule(id int64, newDate time.Time) error {
	const query = `UPDATE tasks SET execution_date = ?, status = ? WHERE id = ?`
	_, err := r.db.Exec(query, newDate.Format(time.RFC3339), model.StatusUpcoming, id)
	if err != nil {
		return fmt.Errorf("reschedule task %d: %w", id, err)
	}
	return nil
}

// Delete permanently removes a task from the database.
func (r *TaskRepository) Delete(id int64) error {
	const query = `DELETE FROM tasks WHERE id = ?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}
	return nil
}

// queryTasks is a helper that runs a query and scans rows into Task structs.
func (r *TaskRepository) queryTasks(query string, args ...any) ([]model.Task, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		var dateStr string
		if err := rows.Scan(&t.ID, &t.Name, &dateStr, &t.Status); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		t.ExecutionDate, err = time.Parse(time.RFC3339, dateStr)
		if err != nil {
			return nil, fmt.Errorf("parse execution_date: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}
	return tasks, nil
}
