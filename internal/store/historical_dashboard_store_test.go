package store_test

// Unit tests for ProjectStore.ListClosedWithTaskCounts.
// Gherkin source: features/historical-dashboard.feature
//
// All tests use an isolated in-memory SQLite database via the newStore helper
// defined in project_store_test.go in the same package.
//
// ListClosedWithTaskCounts does not exist yet — every test will fail with a
// compile error or "undefined" until the method is implemented.

import (
	"testing"
	"time"

	"github.com/vibed-coded/tuido/internal/domain"
)

// --------------------------------------------------------------------------
// Scenario: Historical Dashboard shows only Closed Projects
// --------------------------------------------------------------------------

// ListClosedWithTaskCounts must return only Closed Projects.
// Open Projects must not appear in the result.
func TestListClosedWithTaskCounts_ExcludesOpenProjects(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "Open Project", "", nil)

	closed := mustCreate(t, s, "Closed Project", "", nil)
	if err := s.SetState(closed.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row (Closed Project only), got %d", len(rows))
	}
	if rows[0].Project.Name != "Closed Project" {
		t.Errorf("expected row for %q, got %q", "Closed Project", rows[0].Project.Name)
	}
	if rows[0].Project.State != domain.StateClosed {
		t.Errorf("expected state Closed, got %q", rows[0].Project.State)
	}
}

// --------------------------------------------------------------------------
// Scenario: Closed Tasks are excluded from task count totals
// --------------------------------------------------------------------------

// Given a Closed Project with 1 Open Task, 2 Done Tasks, and 3 Closed Tasks,
// ListClosedWithTaskCounts returns OpenCount=1 and Total=3 for that Project.
// Closed Tasks must not contribute to either numerator or denominator.
func TestListClosedWithTaskCounts_ClosedTasksExcludedFromCounts(t *testing.T) {
	s := newStore(t)

	p := mustCreate(t, s, "Mixed Tasks Project", "", nil)
	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	if _, err := s.CreateTask(p.ID, "open task", domain.StateOpen); err != nil {
		t.Fatalf("CreateTask(Open): %v", err)
	}
	for i := 0; i < 2; i++ {
		if _, err := s.CreateTask(p.ID, "done task", domain.StateDone); err != nil {
			t.Fatalf("CreateTask(Done): %v", err)
		}
	}
	for i := 0; i < 3; i++ {
		if _, err := s.CreateTask(p.ID, "closed task", domain.StateClosed); err != nil {
			t.Fatalf("CreateTask(Closed): %v", err)
		}
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	row := rows[0]
	if row.OpenCount != 1 {
		t.Errorf("expected OpenCount=1, got %d", row.OpenCount)
	}
	// Total = Open + Done = 1 + 2 = 3; Closed Tasks excluded.
	if row.Total != 3 {
		t.Errorf("expected Total=3 (Open+Done), got %d", row.Total)
	}
}

// --------------------------------------------------------------------------
// Scenario: Project with no Tasks shows a zero task count
// --------------------------------------------------------------------------

// ListClosedWithTaskCounts returns OpenCount=0 and Total=0 for a Closed
// Project that has no Tasks at all.
func TestListClosedWithTaskCounts_ZeroCountsForProjectWithNoTasks(t *testing.T) {
	s := newStore(t)

	p := mustCreate(t, s, "Empty Closed Project", "", nil)
	if err := s.SetState(p.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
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
// Scenario: Projects are ordered by name ascending
// --------------------------------------------------------------------------

// ListClosedWithTaskCounts must return Closed Projects ordered by name
// ascending (default SQLite collation — case-insensitive for ASCII).
func TestListClosedWithTaskCounts_OrderedByNameAscending(t *testing.T) {
	s := newStore(t)

	for _, name := range []string{"Zebra", "Apple", "Mango"} {
		p := mustCreate(t, s, name, "", nil)
		if err := s.SetState(p.ID, domain.StateClosed); err != nil {
			t.Fatalf("SetState(Closed) for %q: %v", name, err)
		}
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	expected := []string{"Apple", "Mango", "Zebra"}
	for i, want := range expected {
		got := rows[i].Project.Name
		if got != want {
			t.Errorf("row[%d]: expected %q, got %q", i, want, got)
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Empty state — no Closed Projects
// --------------------------------------------------------------------------

// ListClosedWithTaskCounts returns a non-nil empty slice when no Closed
// Projects exist.
func TestListClosedWithTaskCounts_ReturnsEmptySliceWhenNoClosedProjects(t *testing.T) {
	s := newStore(t)

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}
	if rows == nil {
		t.Error("expected non-nil empty slice, got nil")
	}
	if len(rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(rows))
	}
}

// --------------------------------------------------------------------------
// Due date propagation
// --------------------------------------------------------------------------

// The DueDateStr field must be formatted as ISO 8601 (2006-01-02) when a due
// date is set, and empty string when no due date is set.
func TestListClosedWithTaskCounts_DueDateStrFormattedAsISO8601(t *testing.T) {
	s := newStore(t)

	due, _ := time.Parse("2006-01-02", "2026-06-30")
	withDue := mustCreate(t, s, "Gamma", "", &due)
	if err := s.SetState(withDue.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	noDue := mustCreate(t, s, "Delta", "", nil)
	if err := s.SetState(noDue.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows (ordered by name: Delta, Gamma), got %d", len(rows))
	}

	// Name ordering: Delta < Gamma alphabetically.
	if rows[0].DueDateStr != "" {
		t.Errorf("Delta: expected empty DueDateStr, got %q", rows[0].DueDateStr)
	}
	if rows[1].DueDateStr != "2026-06-30" {
		t.Errorf("Gamma: expected DueDateStr %q, got %q", "2026-06-30", rows[1].DueDateStr)
	}
}

// --------------------------------------------------------------------------
// Isolation — must not return Open Projects when both states exist
// --------------------------------------------------------------------------

// ListClosedWithTaskCounts must not be affected by the presence of Open
// Projects in the same database. Open Projects have the same schema and must
// be filtered out by state.
func TestListClosedWithTaskCounts_DoesNotReturnOpenProjects(t *testing.T) {
	s := newStore(t)

	mustCreate(t, s, "Open Alpha", "", nil)
	mustCreate(t, s, "Open Beta", "", nil)

	closed := mustCreate(t, s, "Closed Only", "", nil)
	if err := s.SetState(closed.ID, domain.StateClosed); err != nil {
		t.Fatalf("SetState(Closed): %v", err)
	}

	rows, err := s.ListClosedWithTaskCounts()
	if err != nil {
		t.Fatalf("ListClosedWithTaskCounts: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 closed row, got %d", len(rows))
	}
	if rows[0].Project.Name != "Closed Only" {
		t.Errorf("expected %q, got %q", "Closed Only", rows[0].Project.Name)
	}
}
