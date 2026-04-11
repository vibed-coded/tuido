package domain_test

// Unit tests for the Project domain model.
// These tests drive the internal design of domain.Project and its state
// transitions. All tests call production code that does not yet exist and
// must fail.

import (
	"testing"
	"time"

	"github.com/vibed-coded/tuido/internal/domain"
)

// --------------------------------------------------------------------------
// Project construction
// --------------------------------------------------------------------------

// Scenario: Create a Project with a name only
// A newly created Project has the name supplied and state Open.
func TestNewProject_WithNameOnly_HasStateOpen(t *testing.T) {
	p := newTestProject(t, "tuido core", "", nil)
	if p.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", p.State)
	}
}

func TestNewProject_WithNameOnly_StoresName(t *testing.T) {
	p := newTestProject(t, "tuido core", "", nil)
	if p.Name != "tuido core" {
		t.Errorf("expected name %q, got %q", "tuido core", p.Name)
	}
}

// Scenario: Create a Project with an optional description
func TestNewProject_WithDescription_StoresDescription(t *testing.T) {
	p := newTestProject(t, "tuido core", "Core domain work", nil)
	if p.Description != "Core domain work" {
		t.Errorf("expected description %q, got %q", "Core domain work", p.Description)
	}
}

func TestNewProject_WithDescription_HasStateOpen(t *testing.T) {
	p := newTestProject(t, "tuido core", "Core domain work", nil)
	if p.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", p.State)
	}
}

// Scenario: Create a Project with an optional due date
func TestNewProject_WithDueDate_StoresDueDate(t *testing.T) {
	due := mustParseDate(t, "2026-05-01")
	p := newTestProject(t, "tuido core", "", &due)
	if p.DueDate == nil {
		t.Fatal("expected DueDate to be set, got nil")
	}
	if !p.DueDate.Equal(due) {
		t.Errorf("expected due date %v, got %v", due, *p.DueDate)
	}
}

func TestNewProject_WithDueDate_HasStateOpen(t *testing.T) {
	due := mustParseDate(t, "2026-05-01")
	p := newTestProject(t, "tuido core", "", &due)
	if p.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", p.State)
	}
}

// --------------------------------------------------------------------------
// Project.Close — state transition Open → Closed
// --------------------------------------------------------------------------

// Scenario: Close an Open Project
func TestProject_Close_TransitionsStateToClosedWhenOpen(t *testing.T) {
	p := newTestProject(t, "tuido core", "", nil)
	if err := p.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if p.State != domain.StateClosed {
		t.Errorf("expected state Closed after Close(), got %q", p.State)
	}
}

// Scenario: Task state is not changed when a Project is closed
// Close() must not touch the state of sibling Task values.
func TestProject_Close_DoesNotModifyTaskStates(t *testing.T) {
	p := newTestProject(t, "tuido core", "", nil)
	openTask := &domain.Task{ID: 1, ProjectID: p.ID, Name: "open task", State: domain.StateOpen}
	doneTask := &domain.Task{ID: 2, ProjectID: p.ID, Name: "done task", State: domain.StateDone}

	if err := p.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	if openTask.State != domain.StateOpen {
		t.Errorf("expected Open Task to remain Open after Project.Close(), got %q", openTask.State)
	}
	if doneTask.State != domain.StateDone {
		t.Errorf("expected Done Task to remain Done after Project.Close(), got %q", doneTask.State)
	}
}

// --------------------------------------------------------------------------
// Project.Reopen — state transition Closed → Open
// --------------------------------------------------------------------------

// Scenario: Reopen a Closed Project
func TestProject_Reopen_TransitionsStateToOpenWhenClosed(t *testing.T) {
	p := newTestProject(t, "old work", "", nil)
	p.State = domain.StateClosed

	if err := p.Reopen(); err != nil {
		t.Fatalf("Reopen returned error: %v", err)
	}
	if p.State != domain.StateOpen {
		t.Errorf("expected state Open after Reopen(), got %q", p.State)
	}
}

// Scenario: Task state is not changed when a Project is reopened
func TestProject_Reopen_DoesNotModifyTaskStates(t *testing.T) {
	p := newTestProject(t, "old work", "", nil)
	p.State = domain.StateClosed
	openTask := &domain.Task{ID: 1, ProjectID: p.ID, Name: "open task", State: domain.StateOpen}
	doneTask := &domain.Task{ID: 2, ProjectID: p.ID, Name: "done task", State: domain.StateDone}

	if err := p.Reopen(); err != nil {
		t.Fatalf("Reopen returned error: %v", err)
	}

	if openTask.State != domain.StateOpen {
		t.Errorf("expected Open Task to remain Open after Project.Reopen(), got %q", openTask.State)
	}
	if doneTask.State != domain.StateDone {
		t.Errorf("expected Done Task to remain Done after Project.Reopen(), got %q", doneTask.State)
	}
}

// --------------------------------------------------------------------------
// helpers
// --------------------------------------------------------------------------

// newTestProject calls domain.NewProject which does not yet exist.
// This helper will panic/fail until the constructor is implemented.
func newTestProject(t *testing.T, name, description string, dueDate *time.Time) *domain.Project {
	t.Helper()
	p, err := domain.NewProject(name, description, dueDate)
	if err != nil {
		t.Fatalf("NewProject(%q, %q, %v): %v", name, description, dueDate, err)
	}
	return p
}

func mustParseDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("mustParseDate(%q): %v", s, err)
	}
	return d
}
