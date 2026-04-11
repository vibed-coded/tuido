package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/vibed-coded/tuido/internal/domain"
)

// ProjectStore handles persistence for Projects.
type ProjectStore struct {
	db *sql.DB
}

// NewProjectStore creates a new ProjectStore backed by db.
func NewProjectStore(db *sql.DB) *ProjectStore {
	return &ProjectStore{db: db}
}

// Migrate applies the schema DDL to the given database.
func Migrate(db *sql.DB) error {
	stmts := []string{
		`PRAGMA foreign_keys = ON`,
		`CREATE TABLE IF NOT EXISTS projects (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			name        TEXT    NOT NULL,
			description TEXT    NOT NULL DEFAULT '',
			due_date    TEXT,
			state       TEXT    NOT NULL DEFAULT 'Open'
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id  INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
			name        TEXT    NOT NULL,
			description TEXT    NOT NULL DEFAULT '',
			priority    INTEGER NOT NULL DEFAULT 2,
			state       TEXT    NOT NULL DEFAULT 'Open',
			position    INTEGER NOT NULL DEFAULT 0
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

// Create persists a new Project and returns it with its assigned ID.
func (s *ProjectStore) Create(name, description string, dueDate *time.Time) (*domain.Project, error) {
	var dueDateStr *string
	if dueDate != nil {
		s := dueDate.Format("2006-01-02")
		dueDateStr = &s
	}

	res, err := s.db.Exec(
		`INSERT INTO projects (name, description, due_date, state) VALUES (?, ?, ?, ?)`,
		name, description, dueDateStr, string(domain.StateOpen),
	)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}

	return s.GetByID(id)
}

// List returns all Projects regardless of state.
func (s *ProjectStore) List() ([]*domain.Project, error) {
	rows, err := s.db.Query(`SELECT id, name, description, due_date, state FROM projects`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	if projects == nil {
		projects = []*domain.Project{}
	}
	return projects, rows.Err()
}

// GetByID returns the Project with the given ID.
func (s *ProjectStore) GetByID(id int64) (*domain.Project, error) {
	row := s.db.QueryRow(`SELECT id, name, description, due_date, state FROM projects WHERE id = ?`, id)
	p, err := scanProject(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project %d not found", id)
	}
	return p, err
}

// Update replaces the name, description, and due date of an existing Project.
func (s *ProjectStore) Update(id int64, name, description string, dueDate *time.Time) (*domain.Project, error) {
	var dueDateStr *string
	if dueDate != nil {
		s := dueDate.Format("2006-01-02")
		dueDateStr = &s
	}

	_, err := s.db.Exec(
		`UPDATE projects SET name = ?, description = ?, due_date = ? WHERE id = ?`,
		name, description, dueDateStr, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}

	return s.GetByID(id)
}

// SetState persists the given state on the Project.
// Task states are not modified.
func (s *ProjectStore) SetState(id int64, state domain.State) error {
	_, err := s.db.Exec(`UPDATE projects SET state = ? WHERE id = ?`, string(state), id)
	if err != nil {
		return fmt.Errorf("set project state: %w", err)
	}
	return nil
}

// Delete permanently removes a Project and all of its Tasks.
// A transaction is used to ensure foreign key enforcement runs on the same
// connection as the DELETE (SQLite FK pragma is per-connection).
func (s *ProjectStore) Delete(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		return fmt.Errorf("enable foreign keys: %w", err)
	}
	// Manually delete tasks first in case FK cascade is not enforced.
	if _, err := tx.Exec(`DELETE FROM tasks WHERE project_id = ?`, id); err != nil {
		return fmt.Errorf("delete tasks: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM projects WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	return tx.Commit()
}

// CountByName returns the number of Projects with the given name.
func (s *ProjectStore) CountByName(name string) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM projects WHERE name = ?`, name).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count by name: %w", err)
	}
	return count, nil
}

// TasksForProject returns all Tasks belonging to the given Project ID.
func (s *ProjectStore) TasksForProject(projectID int64) ([]*domain.Task, error) {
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

// CreateTaskFull creates a Task within a Project with full parameters.
// It assigns the given Position and Priority and sets state to Open.
func (s *ProjectStore) CreateTaskFull(projectID int64, name, description string, priority domain.Priority, position int) (*domain.Task, error) {
	res, err := s.db.Exec(
		`INSERT INTO tasks (project_id, name, description, priority, state, position) VALUES (?, ?, ?, ?, ?, ?)`,
		projectID, name, description, int(priority), string(domain.StateOpen), position,
	)
	if err != nil {
		return nil, fmt.Errorf("create task full: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}

	t := &domain.Task{}
	err = s.db.QueryRow(
		`SELECT id, project_id, name, description, priority, state, position FROM tasks WHERE id = ?`, id,
	).Scan(&t.ID, &t.ProjectID, &t.Name, &t.Description, &t.Priority, &t.State, &t.Position)
	if err != nil {
		return nil, fmt.Errorf("fetch created task: %w", err)
	}
	return t, nil
}

// CreateTask creates a Task within a Project with the given initial state.
// Used only in tests to seed world state.
func (s *ProjectStore) CreateTask(projectID int64, name string, state domain.State) (*domain.Task, error) {
	res, err := s.db.Exec(
		`INSERT INTO tasks (project_id, name, state, position) VALUES (?, ?, ?, 0)`,
		projectID, name, string(state),
	)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("last insert id: %w", err)
	}

	t := &domain.Task{}
	err = s.db.QueryRow(
		`SELECT id, project_id, name, description, priority, state, position FROM tasks WHERE id = ?`, id,
	).Scan(&t.ID, &t.ProjectID, &t.Name, &t.Description, &t.Priority, &t.State, &t.Position)
	if err != nil {
		return nil, fmt.Errorf("fetch created task: %w", err)
	}

	return t, nil
}

// --------------------------------------------------------------------------
// internal helpers
// --------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...any) error
}

func scanProject(s scanner) (*domain.Project, error) {
	p := &domain.Project{}
	var dueDateStr *string
	if err := s.Scan(&p.ID, &p.Name, &p.Description, &dueDateStr, &p.State); err != nil {
		return nil, err
	}
	if dueDateStr != nil {
		t, err := time.Parse("2006-01-02", *dueDateStr)
		if err != nil {
			return nil, fmt.Errorf("parse due_date %q: %w", *dueDateStr, err)
		}
		p.DueDate = &t
	}
	return p, nil
}
