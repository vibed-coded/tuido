package domain

import (
	"fmt"
	"time"
)

// State represents the lifecycle state of a Project or Task.
type State string

const (
	StateOpen   State = "Open"
	StateDone   State = "Done"
	StateClosed State = "Closed"
)

// Priority is a visual label on a Task indicating relative importance.
// Stored as a numeric value: High=1, Medium=2, Low=3.
type Priority int

const (
	PriorityHigh   Priority = 1
	PriorityMedium Priority = 2
	PriorityLow    Priority = 3
)

// Project is a named container that groups related Tasks.
// It has an optional due date and a state (Open, Closed).
type Project struct {
	ID          int64
	Name        string
	Description string
	DueDate     *time.Time
	State       State
}

// Task is a unit of work that belongs to exactly one Project.
type Task struct {
	ID          int64
	ProjectID   int64
	Name        string
	Description string
	Priority    Priority
	State       State
	Position    int
}

// NewTask creates a new Task with state Open belonging to projectID.
func NewTask(projectID int64, name, description string, priority Priority, position int) (*Task, error) {
	return &Task{
		ProjectID:   projectID,
		Name:        name,
		Description: description,
		Priority:    priority,
		State:       StateOpen,
		Position:    position,
	}, nil
}

// TransitionTo changes the Task's state to the given target state.
// All transitions between Open, Done, and Closed are permitted.
// Transitioning to the current state is a no-op and returns no error.
func (t *Task) TransitionTo(target State) error {
	switch target {
	case StateOpen, StateDone, StateClosed:
		t.State = target
		return nil
	default:
		return fmt.Errorf("unknown state %q", target)
	}
}

// NewProject creates a new Project with state Open.
func NewProject(name, description string, dueDate *time.Time) (*Project, error) {
	return &Project{
		Name:        name,
		Description: description,
		DueDate:     dueDate,
		State:       StateOpen,
	}, nil
}

// Close transitions a Project from Open to Closed.
// Task states are not modified.
func (p *Project) Close() error {
	p.State = StateClosed
	return nil
}

// Reopen transitions a Project from Closed to Open.
// Task states are not modified.
func (p *Project) Reopen() error {
	p.State = StateOpen
	return nil
}
