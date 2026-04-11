package store

import (
	"database/sql"
	"fmt"

	"github.com/vibed-coded/tuido/internal/domain"
)

// TaskStore handles persistence for Tasks.
type TaskStore struct {
	db *sql.DB
}

// NewTaskStore creates a new TaskStore backed by db.
func NewTaskStore(db *sql.DB) *TaskStore {
	return &TaskStore{db: db}
}

// CreateTask persists a new Task belonging to projectID and returns it with its assigned ID.
// The Task is created in state Open.
func (s *TaskStore) CreateTask(projectID int64, name, description string, priority domain.Priority, position int) (*domain.Task, error) {
	res, err := s.db.Exec(
		`INSERT INTO tasks (project_id, name, description, priority, state, position) VALUES (?, ?, ?, ?, ?, ?)`,
		projectID, name, description, int(priority), string(domain.StateOpen), position,
	)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}

	return s.GetTaskByID(id)
}

// TasksForProject returns all Tasks belonging to projectID ordered by ascending position.
func (s *TaskStore) TasksForProject(projectID int64) ([]*domain.Task, error) {
	rows, err := s.db.Query(
		`SELECT id, project_id, name, description, priority, state, position FROM tasks WHERE project_id = ? ORDER BY position ASC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("tasks for project: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t := &domain.Task{}
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Name, &t.Description, &t.Priority, &t.State, &t.Position); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []*domain.Task{}
	}
	return tasks, rows.Err()
}

// GetTaskByID returns the Task with the given id.
func (s *TaskStore) GetTaskByID(id int64) (*domain.Task, error) {
	t := &domain.Task{}
	err := s.db.QueryRow(
		`SELECT id, project_id, name, description, priority, state, position FROM tasks WHERE id = ?`, id,
	).Scan(&t.ID, &t.ProjectID, &t.Name, &t.Description, &t.Priority, &t.State, &t.Position)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get task by id: %w", err)
	}
	return t, nil
}

// UpdateTask replaces the name, description, and priority of an existing Task.
func (s *TaskStore) UpdateTask(id int64, name, description string, priority domain.Priority) (*domain.Task, error) {
	_, err := s.db.Exec(
		`UPDATE tasks SET name = ?, description = ?, priority = ? WHERE id = ?`,
		name, description, int(priority), id,
	)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	return s.GetTaskByID(id)
}

// SetTaskState persists the given state on the Task.
func (s *TaskStore) SetTaskState(id int64, state domain.State) error {
	_, err := s.db.Exec(`UPDATE tasks SET state = ? WHERE id = ?`, string(state), id)
	if err != nil {
		return fmt.Errorf("set task state: %w", err)
	}
	return nil
}

// DeleteTask permanently removes the Task with the given id.
func (s *TaskStore) DeleteTask(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return nil
}

// CountTasksByName returns the number of Tasks with the given name in projectID.
func (s *TaskStore) CountTasksByName(projectID int64, name string) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE project_id = ? AND name = ?`, projectID, name,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count tasks by name: %w", err)
	}
	return count, nil
}

// MoveTaskBefore moves taskID so that it appears immediately before beforeTaskID
// in the Project's Position order. Position values for affected Tasks are updated.
func (s *TaskStore) MoveTaskBefore(taskID, beforeTaskID int64) error {
	// Fetch both tasks.
	moving, err := s.GetTaskByID(taskID)
	if err != nil {
		return fmt.Errorf("move task: get moving task: %w", err)
	}
	before, err := s.GetTaskByID(beforeTaskID)
	if err != nil {
		return fmt.Errorf("move task: get before task: %w", err)
	}

	// Fetch all tasks for the project in position order.
	tasks, err := s.TasksForProject(moving.ProjectID)
	if err != nil {
		return fmt.Errorf("move task: list tasks: %w", err)
	}

	// Build the new order: remove moving task, then insert before the reference task.
	ordered := make([]*domain.Task, 0, len(tasks))
	for _, t := range tasks {
		if t.ID != moving.ID {
			ordered = append(ordered, t)
		}
	}

	final := make([]*domain.Task, 0, len(tasks))
	for _, t := range ordered {
		if t.ID == before.ID {
			final = append(final, moving)
		}
		final = append(final, t)
	}

	// Assign sequential positions starting from 1.
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("move task: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for i, t := range final {
		newPos := i + 1
		if _, err := tx.Exec(`UPDATE tasks SET position = ? WHERE id = ?`, newPos, t.ID); err != nil {
			return fmt.Errorf("move task: update position: %w", err)
		}
	}

	return tx.Commit()
}
