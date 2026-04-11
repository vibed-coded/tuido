package store_test

// Unit tests for ProjectStore.ListOpenWithTaskCounts.
// Gherkin source: .craft/features/active-dashboard.feature
//
// Each test uses an isolated in-memory SQLite database via openTestDB / newStore
// helpers (defined in project_store_test.go in the same package).
//
// All tests call ListOpenWithTaskCounts which is not yet implemented and will
// panic: these tests must fail before implementation exists.

import (
	"testing"
	"time"

	"github.com/vibed-coded/tuido/internal/domain"
)

// --------------------------------------------------------------------------
// Scenario: Closed Projects are excluded from the Active Dashboard
// --------------------------------------------------------------------------

// ListOpenWithTaskCounts must not return Closed Projects.
func TestListOpenWithTaskCounts_ExcludesClosedProjects(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "Open Project", "", nil)

	closed := mustCreate(t, s, "Closed Project", "", nil)
	if err := s.SetState(closed.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row (Open Project only), got %d", len(rows))
	}
	if rows[0].Project.Name != "Open Project" {
		t.Errorf("expected row for %q, got %q", "Open Project", rows[0].Project.Name)
	}
}

// --------------------------------------------------------------------------
// Scenario: Closed Tasks are excluded from task count totals
// --------------------------------------------------------------------------

// Given an Open Project with one Open Task, one Done Task, and one Closed Task,
// ListOpenWithTaskCounts returns OpenCount=1 and Total=2 for that Project.
func TestListOpenWithTaskCounts_ClosedTasksExcludedFromCounts(t *testing.T) {
	s := newStore(t)

	p := mustCreate(t, s, "Mixed Tasks Project", "", nil)
	if _, err := s.CreateTask(p.ID, "open task", domain.StateOpen); err != nil {
		t.Fatalf("CreateTask(Open): %v", err)
	}
	if _, err := s.CreateTask(p.ID, "done task", domain.StateDone); err != nil {
		t.Fatalf("CreateTask(Done): %v", err)
	}
	if _, err := s.CreateTask(p.ID, "closed task", domain.StateClosed); err != nil {
		t.Fatalf("CreateTask(Closed): %v", err)
	}

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	row := rows[0]
	if row.OpenCount != 1 {
		t.Errorf("expected OpenCount=1, got %d", row.OpenCount)
	}
	if row.Total != 2 {
		t.Errorf("expected Total=2 (Open+Done), got %d", row.Total)
	}
}

// --------------------------------------------------------------------------
// Scenario: Project with no Tasks shows zero task counts
// --------------------------------------------------------------------------

// ListOpenWithTaskCounts returns OpenCount=0 and Total=0 for a Project that has
// no Tasks at all.
func TestListOpenWithTaskCounts_ZeroCountsForProjectWithNoTasks(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "Empty Project", "", nil)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	row := rows[0]
	if row.OpenCount != 0 {
		t.Errorf("expected OpenCount=0, got %d", row.OpenCount)
	}
	if row.Total != 0 {
		t.Errorf("expected Total=0, got %d", row.Total)
	}
}

// --------------------------------------------------------------------------
// Scenario: Projects with a due date are ordered before Projects without one
// --------------------------------------------------------------------------

// The Project with a due date must appear before the Project without one.
func TestListOpenWithTaskCounts_DueDateProjectsBeforeNullDueDate(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "No Due Date", "", nil)
	due, _ := time.Parse("2006-01-02", "2026-06-01")
	mustCreate(t, s, "Has Due Date", "", &due)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].Project.Name != "Has Due Date" {
		t.Errorf("expected Project with due date first, got %q", rows[0].Project.Name)
	}
	if rows[1].Project.Name != "No Due Date" {
		t.Errorf("expected Project without due date last, got %q", rows[1].Project.Name)
	}
}

// --------------------------------------------------------------------------
// Scenario: Open Projects with due dates are ordered by due date ascending
// --------------------------------------------------------------------------

// Projects with due dates must be sorted earliest first.
func TestListOpenWithTaskCounts_DueDatesOrderedAscending(t *testing.T) {
	s := newStore(t)

	due1, _ := time.Parse("2006-01-02", "2026-07-01")
	due2, _ := time.Parse("2006-01-02", "2026-05-01")
	due3, _ := time.Parse("2006-01-02", "2026-09-01")
	mustCreate(t, s, "July", "", &due1)
	mustCreate(t, s, "May", "", &due2)
	mustCreate(t, s, "September", "", &due3)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	expected := []string{"May", "July", "September"}
	for i, name := range expected {
		if rows[i].Project.Name != name {
			t.Errorf("row[%d]: expected %q, got %q", i, name, rows[i].Project.Name)
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Open Projects without a due date are ordered by ID ascending
// --------------------------------------------------------------------------

// Projects without a due date must be sorted by ID ascending (insertion order
// when IDs are auto-incremented).
func TestListOpenWithTaskCounts_NullDueDateOrderedByIDAscending(t *testing.T) {
	s := newStore(t)

	first := mustCreate(t, s, "First", "", nil)
	second := mustCreate(t, s, "Second", "", nil)
	third := mustCreate(t, s, "Third", "", nil)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	ids := []int64{first.ID, second.ID, third.ID}
	for i, want := range ids {
		got := rows[i].Project.ID
		if got != want {
			t.Errorf("row[%d]: expected ID=%d, got ID=%d", i, want, got)
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Empty state — no Open Projects
// --------------------------------------------------------------------------

// ListOpenWithTaskCounts returns an empty (non-nil) slice when no Open Projects
// exist.
func TestListOpenWithTaskCounts_ReturnsEmptySliceWhenNoOpenProjects(t *testing.T) {
	s := newStore(t)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}
	if rows == nil {
		t.Error("expected non-nil empty slice, got nil")
	}
	if len(rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(rows))
	}
}

// --------------------------------------------------------------------------
// Due date display format
// --------------------------------------------------------------------------

// The DueDateStr field must be formatted as ISO 8601 (2006-01-02) when a due
// date is set, and empty string when no due date is set.
func TestListOpenWithTaskCounts_DueDateStrFormattedAsISO8601(t *testing.T) {
	s := newStore(t)

	due, _ := time.Parse("2006-01-02", "2026-12-31")
	mustCreate(t, s, "With Due Date", "", &due)
	mustCreate(t, s, "Without Due Date", "", nil)

	rows, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}

	// First row has due date (nulls last ordering)
	if rows[0].DueDateStr != "2026-12-31" {
		t.Errorf("expected DueDateStr %q, got %q", "2026-12-31", rows[0].DueDateStr)
	}
	// Second row has no due date
	if rows[1].DueDateStr != "" {
		t.Errorf("expected empty DueDateStr for Project without due date, got %q", rows[1].DueDateStr)
	}
}

// --------------------------------------------------------------------------
// ListOpenWithTaskCounts must not interfere with List
// --------------------------------------------------------------------------

// Calling ListOpenWithTaskCounts must not affect the result of List.
// List must still return ALL Projects including Closed ones.
func TestListOpenWithTaskCounts_DoesNotAffectList(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "Open A", "", nil)
	closed := mustCreate(t, s, "Closed B", "", nil)
	if err := s.SetState(closed.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	// Call the dashboard method first
	_, err := s.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("ListOpenWithTaskCounts: %v", err)
	}

	// List must still return both
	all, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("List expected 2 Projects after calling ListOpenWithTaskCounts, got %d", len(all))
	}
}
