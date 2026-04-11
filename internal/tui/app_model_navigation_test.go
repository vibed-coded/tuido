package tui_test

// Unit tests for AppModel navigation — specifically the bug where navigating
// from the Historical Dashboard back to the Active Dashboard discards newly
// created Projects.
//
// Regression test: after creating a Project, navigating to the Historical
// Dashboard, and pressing ctrl+a to return, the Active Dashboard must show
// the previously created Project — not the empty-state call-to-action.

import (
	"database/sql"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/store"
	"github.com/vibed-coded/tuido/internal/tui"
)

// TestAppModel_ReturnToActiveDashboard_ShowsProjectCreatedAfterInit verifies
// that a Project created after AppModel was initialised is visible on the
// Active Dashboard when the user returns from the Historical Dashboard.
//
// Regression: AppModel was holding a stale activeRows slice and did not
// re-query the store on ctrl+a.
func TestAppModel_ReturnToActiveDashboard_ShowsProjectCreatedAfterInit(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ps := store.NewProjectStore(db)

	// Construct the AppModel before any Projects exist — empty Active Dashboard.
	rows, err := ps.ListOpenWithTaskCounts()
	if err != nil {
		t.Fatalf("initial ListOpenWithTaskCounts: %v", err)
	}
	app := tui.NewAppModelWithStore(rows, ps)

	// Create a new Project after the model is already constructed.
	_, err = ps.Create("My New Project", "", nil)
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}

	// Navigate to the Historical Dashboard.
	hMsg := tea.KeyMsg{Type: tea.KeyCtrlH}
	afterH, _ := app.Update(hMsg)

	// Navigate back to the Active Dashboard.
	aMsg := tea.KeyMsg{Type: tea.KeyCtrlA}
	afterA, cmd := afterH.(tea.Model).Update(aMsg)

	// If the model returns a Cmd to reload rows, execute it and feed back the
	// resulting message so the transition completes synchronously.
	if cmd != nil {
		msg := cmd()
		if msg != nil {
			afterA, _ = afterA.(tea.Model).Update(msg)
		}
	}

	// The model must be showing the Active Dashboard.
	type activeDashboarder interface{ IsShowingActiveDashboard() bool }
	ad, ok := afterA.(activeDashboarder)
	if !ok {
		t.Fatalf("expected model to implement IsShowingActiveDashboard(), got %T", afterA)
	}
	if !ad.IsShowingActiveDashboard() {
		t.Error("expected AppModel to be showing the Active Dashboard after ctrl+a")
	}

	// The Active Dashboard must contain the newly created Project.
	view := afterA.(tea.Model).(interface{ View() string }).View()
	if !strings.Contains(view, "My New Project") {
		t.Errorf("expected Active Dashboard to show 'My New Project' after returning from Historical Dashboard, got:\n%s", view)
	}
}
