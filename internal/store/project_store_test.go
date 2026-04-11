package store_test

// Unit tests for ProjectStore persistence behaviour.
// All tests use an in-memory SQLite database seeded via store.Migrate.
// These tests call production code that does not yet exist and must fail.

import (
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite" // driver registered once for all store tests in testmain_test.go

	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// --------------------------------------------------------------------------
// helpers
// --------------------------------------------------------------------------

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newStore(t *testing.T) *store.ProjectStore {
	t.Helper()
	return store.NewProjectStore(openTestDB(t))
}

func mustCreate(t *testing.T, s *store.ProjectStore, name, description string, dueDate *time.Time) *domain.Project {
	t.Helper()
	p, err := s.Create(name, description, dueDate)
	if err != nil {
		t.Fatalf("Create(%q): %v", name, err)
	}
	return p
}

// --------------------------------------------------------------------------
// Create
// --------------------------------------------------------------------------

// Scenario: Create a Project with a name only
func TestProjectStore_Create_AssignsID(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)
	if p.ID == 0 {
		t.Error("expected non-zero ID after Create")
	}
}

func TestProjectStore_Create_SetsStateOpen(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)
	if p.State != domain.StateOpen {
		t.Errorf("expected state Open, got %q", p.State)
	}
}

func TestProjectStore_Create_StoresName(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)
	if p.Name != "tuido core" {
		t.Errorf("expected name %q, got %q", "tuido core", p.Name)
	}
}

// Scenario: Create a Project with an optional description
func TestProjectStore_Create_StoresDescription(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "Core domain work", nil)
	if p.Description != "Core domain work" {
		t.Errorf("expected description %q, got %q", "Core domain work", p.Description)
	}
}

// Scenario: Create a Project with an optional due date
func TestProjectStore_Create_StoresDueDate(t *testing.T) {
	s := newStore(t)
	due, _ := time.Parse("2006-01-02", "2026-05-01")
	p := mustCreate(t, s, "tuido core", "", &due)
	if p.DueDate == nil {
		t.Fatal("expected DueDate to be set, got nil")
	}
	if !p.DueDate.Equal(due) {
		t.Errorf("expected due date %v, got %v", due, *p.DueDate)
	}
}

// Scenario: Two Projects may share the same name
func TestProjectStore_Create_AllowsDuplicateNames(t *testing.T) {
	s := newStore(t)
	mustCreate(t, s, "tuido core", "", nil)
	mustCreate(t, s, "tuido core", "", nil)

	count, err := s.CountByName("tuido core")
	if err != nil {
		t.Fatalf("CountByName: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 Projects named %q, got %d", "tuido core", count)
	}
}

// --------------------------------------------------------------------------
// List
// --------------------------------------------------------------------------

// Scenario: View a list of all Projects
func TestProjectStore_List_ReturnsAllProjects(t *testing.T) {
	s := newStore(t)
	mustCreate(t, s, "tuido core", "", nil)
	mustCreate(t, s, "tuido extras", "", nil)
	p3 := mustCreate(t, s, "old work", "", nil)
	if err := s.SetState(p3.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState: %v", err)
	}

	projects, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(projects) != 3 {
		t.Errorf("expected 3 Projects, got %d", len(projects))
	}
}

func TestProjectStore_List_ReturnsEmptySliceWhenNoProjectsExist(t *testing.T) {
	s := newStore(t)
	projects, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("expected empty list, got %d Projects", len(projects))
	}
}

// --------------------------------------------------------------------------
// GetByID
// --------------------------------------------------------------------------

// Scenario: View the details of a single Project
func TestProjectStore_GetByID_ReturnsProjectWithMatchingID(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "tuido core", "Core domain work", nil)

	found, err := s.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID(%d): %v", created.ID, err)
	}
	if found.Name != "tuido core" {
		t.Errorf("expected name %q, got %q", "tuido core", found.Name)
	}
	if found.Description != "Core domain work" {
		t.Errorf("expected description %q, got %q", "Core domain work", found.Description)
	}
}

func TestProjectStore_GetByID_ReturnsErrorForMissingProject(t *testing.T) {
	s := newStore(t)
	_, err := s.GetByID(9999)
	if err == nil {
		t.Error("expected error for non-existent ID, got nil")
	}
}

// --------------------------------------------------------------------------
// Update
// --------------------------------------------------------------------------

// Scenario: Update a Project's name, description, and due date
func TestProjectStore_Update_ChangesName(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old name", "", nil)

	due, _ := time.Parse("2006-01-02", "2026-06-01")
	updated, err := s.Update(p.ID, "new name", "updated description", &due)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "new name" {
		t.Errorf("expected name %q, got %q", "new name", updated.Name)
	}
}

func TestProjectStore_Update_ChangesDescription(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old name", "", nil)

	due, _ := time.Parse("2006-01-02", "2026-06-01")
	updated, err := s.Update(p.ID, "new name", "updated description", &due)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Description != "updated description" {
		t.Errorf("expected description %q, got %q", "updated description", updated.Description)
	}
}

func TestProjectStore_Update_ChangesDueDate(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old name", "", nil)

	due, _ := time.Parse("2006-01-02", "2026-06-01")
	updated, err := s.Update(p.ID, "new name", "updated description", &due)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.DueDate == nil || !updated.DueDate.Equal(due) {
		t.Errorf("expected due date %v, got %v", due, updated.DueDate)
	}
}

func TestProjectStore_Update_PreservesState(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old name", "", nil)

	due, _ := time.Parse("2006-01-02", "2026-06-01")
	updated, err := s.Update(p.ID, "new name", "desc", &due)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.State != domain.StateOpen {
		t.Errorf("expected state unchanged (Open), got %q", updated.State)
	}
}

// --------------------------------------------------------------------------
// SetState
// --------------------------------------------------------------------------

// Scenario: Close an Open Project
func TestProjectStore_SetState_ClosesOpenProject(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)

	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	fresh, err := s.GetByID(p.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if fresh.State != domain.StateClosed {
		t.Errorf("expected state Closed, got %q", fresh.State)
	}
}

// Scenario: Reopen a Closed Project
func TestProjectStore_SetState_ReopensClosedProject(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old work", "", nil)
	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	if err := s.SetState(p.ID, domain.StateOpen); err != nil {
		t.Fatalf("SetState(Open): %v", err)
	}

	fresh, err := s.GetByID(p.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if fresh.State != domain.StateOpen {
		t.Errorf("expected state Open after reopen, got %q", fresh.State)
	}
}

// Scenario: Task state is not changed when a Project is closed
func TestProjectStore_SetState_DoesNotChangeTaskStatesWhenClosingProject(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)

	openTask, err := s.CreateTask(p.ID, "open task", domain.StateOpen)
	if err != nil {
		t.Fatalf("CreateTask(Open): %v", err)
	}
	doneTask, err := s.CreateTask(p.ID, "done task", domain.StateDone)
	if err != nil {
		t.Fatalf("CreateTask(Done): %v", err)
	}

	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	tasks, err := s.TasksForProject(p.ID)
	if err != nil {
		t.Fatalf("TasksForProject: %v", err)
	}

	for _, task := range tasks {
		switch task.ID {
		case openTask.ID:
			if task.State != domain.StateOpen {
				t.Errorf("Open Task state changed on Project close: got %q", task.State)
			}
		case doneTask.ID:
			if task.State != domain.StateDone {
				t.Errorf("Done Task state changed on Project close: got %q", task.State)
			}
		}
	}
}

// Scenario: Task state is not changed when a Project is reopened
func TestProjectStore_SetState_DoesNotChangeTaskStatesWhenReopeningProject(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "old work", "", nil)
	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	openTask, err := s.CreateTask(p.ID, "open task", domain.StateOpen)
	if err != nil {
		t.Fatalf("CreateTask(Open): %v", err)
	}
	doneTask, err := s.CreateTask(p.ID, "done task", domain.StateDone)
	if err != nil {
		t.Fatalf("CreateTask(Done): %v", err)
	}

	if err := s.SetState(p.ID, domain.StateOpen); err != nil {
		t.Fatalf("SetState(Open): %v", err)
	}

	tasks, err := s.TasksForProject(p.ID)
	if err != nil {
		t.Fatalf("TasksForProject: %v", err)
	}

	for _, task := range tasks {
		switch task.ID {
		case openTask.ID:
			if task.State != domain.StateOpen {
				t.Errorf("Open Task state changed on Project reopen: got %q", task.State)
			}
		case doneTask.ID:
			if task.State != domain.StateDone {
				t.Errorf("Done Task state changed on Project reopen: got %q", task.State)
			}
		}
	}
}

// --------------------------------------------------------------------------
// Delete
// --------------------------------------------------------------------------

// Scenario: Delete a Project after confirming the action
func TestProjectStore_Delete_RemovesTheProject(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)

	if err := s.Delete(p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	count, err := s.CountByName("tuido core")
	if err != nil {
		t.Fatalf("CountByName: %v", err)
	}
	if count != 0 {
		t.Errorf("expected Project to be deleted, got %d record(s)", count)
	}
}

// Scenario: Deleting a Project permanently removes all of its Tasks
func TestProjectStore_Delete_CascadesTaskDeletion(t *testing.T) {
	s := newStore(t)
	p := mustCreate(t, s, "tuido core", "", nil)

	if _, err := s.CreateTask(p.ID, "task one", domain.StateOpen); err != nil {
		t.Fatalf("CreateTask 1: %v", err)
	}
	if _, err := s.CreateTask(p.ID, "task two", domain.StateDone); err != nil {
		t.Fatalf("CreateTask 2: %v", err)
	}

	if err := s.Delete(p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	tasks, err := s.TasksForProject(p.ID)
	if err != nil {
		t.Fatalf("TasksForProject after delete: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected all Tasks to be deleted, found %d", len(tasks))
	}
}

// Scenario: Cancelling the delete confirmation leaves the Project unchanged
// (No store-level test needed — the store has no concept of confirmation.
//  The cancellation path is exercised in the acceptance layer only.)

// --------------------------------------------------------------------------
// CountByName
// --------------------------------------------------------------------------

func TestProjectStore_CountByName_ReturnsZeroForNonExistentName(t *testing.T) {
	s := newStore(t)
	count, err := s.CountByName("does not exist")
	if err != nil {
		t.Fatalf("CountByName: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0, got %d", count)
	}
}
