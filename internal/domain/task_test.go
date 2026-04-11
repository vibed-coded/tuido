package domain_test

// Unit tests for the Task domain model.
// These tests drive the internal design of domain.Task, its constructor, and
// all six state transitions (Open↔Done, Open↔Closed, Done↔Closed).
// All tests reference production code that does not yet exist and must fail.

import (
	"testing"

	"github.com/vibed-coded/tuido/internal/domain"
)

// --------------------------------------------------------------------------
// Task construction
// --------------------------------------------------------------------------

// NewTask returns a Task with state Open, the supplied name, description,
// priority, and the given position. It belongs to the given projectID.

// Scenario: Creating a Task with a name appends it to the Project in Open state
func TestNewTask_HasStateOpen(t *testing.T) {
	task := newTestTask(t, 1, "Write unit tests", "", domain.PriorityMedium, 1)
	if task.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", task.State)
	}
}

func TestNewTask_StoresName(t *testing.T) {
	task := newTestTask(t, 1, "Write unit tests", "", domain.PriorityMedium, 1)
	if task.Name != "Write unit tests" {
		t.Errorf("expected name %q, got %q", "Write unit tests", task.Name)
	}
}

func TestNewTask_StoresProjectID(t *testing.T) {
	task := newTestTask(t, 42, "Write unit tests", "", domain.PriorityMedium, 1)
	if task.ProjectID != 42 {
		t.Errorf("expected ProjectID 42, got %d", task.ProjectID)
	}
}

// Scenario: Creating a Task with an optional description and priority
func TestNewTask_StoresDescription(t *testing.T) {
	task := newTestTask(t, 1, "Refactor handler", "Simplify error paths", domain.PriorityHigh, 1)
	if task.Description != "Simplify error paths" {
		t.Errorf("expected description %q, got %q", "Simplify error paths", task.Description)
	}
}

func TestNewTask_StoresPriorityHigh(t *testing.T) {
	task := newTestTask(t, 1, "Refactor handler", "Simplify error paths", domain.PriorityHigh, 1)
	if task.Priority != domain.PriorityHigh {
		t.Errorf("expected priority High (%d), got %d", domain.PriorityHigh, task.Priority)
	}
}

func TestNewTask_StoresPriorityMedium(t *testing.T) {
	task := newTestTask(t, 1, "Do something", "", domain.PriorityMedium, 1)
	if task.Priority != domain.PriorityMedium {
		t.Errorf("expected priority Medium (%d), got %d", domain.PriorityMedium, task.Priority)
	}
}

func TestNewTask_StoresPriorityLow(t *testing.T) {
	task := newTestTask(t, 1, "Low importance", "", domain.PriorityLow, 1)
	if task.Priority != domain.PriorityLow {
		t.Errorf("expected priority Low (%d), got %d", domain.PriorityLow, task.Priority)
	}
}

func TestNewTask_StoresPosition(t *testing.T) {
	task := newTestTask(t, 1, "Write unit tests", "", domain.PriorityMedium, 5)
	if task.Position != 5 {
		t.Errorf("expected Position 5, got %d", task.Position)
	}
}

// Scenario: Creating a Task with no description or priority
// Zero-value description and default priority are acceptable.
func TestNewTask_EmptyDescriptionIsAccepted(t *testing.T) {
	task := newTestTask(t, 1, "Quick fix", "", domain.PriorityMedium, 1)
	if task.Description != "" {
		t.Errorf("expected empty description, got %q", task.Description)
	}
}

// --------------------------------------------------------------------------
// Priority constants
// --------------------------------------------------------------------------

// Priority values: High=1, Medium=2, Low=3
func TestPriorityHigh_IsOne(t *testing.T) {
	if domain.PriorityHigh != 1 {
		t.Errorf("expected PriorityHigh == 1, got %d", domain.PriorityHigh)
	}
}

func TestPriorityMedium_IsTwo(t *testing.T) {
	if domain.PriorityMedium != 2 {
		t.Errorf("expected PriorityMedium == 2, got %d", domain.PriorityMedium)
	}
}

func TestPriorityLow_IsThree(t *testing.T) {
	if domain.PriorityLow != 3 {
		t.Errorf("expected PriorityLow == 3, got %d", domain.PriorityLow)
	}
}

// --------------------------------------------------------------------------
// Task state transitions — all six directions are fully reversible
// --------------------------------------------------------------------------

// Scenario: Transitioning a Task from Open to Done
func TestTask_TransitionTo_OpenToDone(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	if err := task.TransitionTo(domain.StateDone); err != nil {
		t.Fatalf("TransitionTo(Done) returned error: %v", err)
	}
	if task.State != domain.StateDone {
		t.Errorf("expected state Done, got %q", task.State)
	}
}

// Scenario: Transitioning a Task from Open to Closed
func TestTask_TransitionTo_OpenToClosed(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	if err := task.TransitionTo(domain.StateClosed); err != nil {
		t.Fatalf("TransitionTo(Closed) returned error: %v", err)
	}
	if task.State != domain.StateClosed {
		t.Errorf("expected state Closed, got %q", task.State)
	}
}

// Scenario: Transitioning a Task from Done back to Open
func TestTask_TransitionTo_DoneToOpen(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	task.State = domain.StateDone

	if err := task.TransitionTo(domain.StateOpen); err != nil {
		t.Fatalf("TransitionTo(Open) from Done returned error: %v", err)
	}
	if task.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", task.State)
	}
}

// Scenario: Transitioning a Task from Closed back to Open
func TestTask_TransitionTo_ClosedToOpen(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	task.State = domain.StateClosed

	if err := task.TransitionTo(domain.StateOpen); err != nil {
		t.Fatalf("TransitionTo(Open) from Closed returned error: %v", err)
	}
	if task.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", task.State)
	}
}

// Scenario: Transitioning a Task from Done to Closed
func TestTask_TransitionTo_DoneToClosed(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	task.State = domain.StateDone

	if err := task.TransitionTo(domain.StateClosed); err != nil {
		t.Fatalf("TransitionTo(Closed) from Done returned error: %v", err)
	}
	if task.State != domain.StateClosed {
		t.Errorf("expected state Closed, got %q", task.State)
	}
}

// Scenario: Transitioning a Task from Closed to Done
func TestTask_TransitionTo_ClosedToDone(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	task.State = domain.StateClosed

	if err := task.TransitionTo(domain.StateDone); err != nil {
		t.Fatalf("TransitionTo(Done) from Closed returned error: %v", err)
	}
	if task.State != domain.StateDone {
		t.Errorf("expected state Done, got %q", task.State)
	}
}

// TransitionTo with the same state is a no-op and must not return an error.
func TestTask_TransitionTo_SameState_IsNoOp(t *testing.T) {
	task := newTestTask(t, 1, "Write tests", "", domain.PriorityMedium, 1)
	if err := task.TransitionTo(domain.StateOpen); err != nil {
		t.Fatalf("TransitionTo same state returned error: %v", err)
	}
	if task.State != domain.StateOpen {
		t.Errorf("expected state Open after no-op transition, got %q", task.State)
	}
}

// --------------------------------------------------------------------------
// helpers
// --------------------------------------------------------------------------

// newTestTask calls domain.NewTask which does not yet exist.
// This helper will fail until the constructor is implemented.
func newTestTask(t *testing.T, projectID int64, name, description string, priority domain.Priority, position int) *domain.Task {
	t.Helper()
	task, err := domain.NewTask(projectID, name, description, priority, position)
	if err != nil {
		t.Fatalf("NewTask(%d, %q, %q, %d, %d): %v", projectID, name, description, priority, position, err)
	}
	return task
}
