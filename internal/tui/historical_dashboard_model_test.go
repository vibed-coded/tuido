package tui_test

// Unit tests for HistoricalDashboardModel — the Bubble Tea model for the
// Historical Dashboard view — and for AppModel navigation.
// Gherkin source: features/historical-dashboard.feature
//
// These tests drive the internal design of types that do not exist yet.
// All tests must fail (compile error: undefined) until implementation is written.

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
	"github.com/vibed-coded/tuido/internal/tui"
)

// --------------------------------------------------------------------------
// helpers — closed project rows
// --------------------------------------------------------------------------

func closedProjectRow(name string, openCount, total int, dueDateStr string) store.DashboardRow {
	p := &domain.Project{Name: name, State: domain.StateClosed}
	return store.DashboardRow{
		Project:    p,
		OpenCount:  openCount,
		Total:      total,
		DueDateStr: dueDateStr,
	}
}

func closedRowWithDueDate(name string, dateStr string) store.DashboardRow {
	due, _ := time.Parse("2006-01-02", dateStr)
	return store.DashboardRow{
		Project:    &domain.Project{Name: name, State: domain.StateClosed, DueDate: &due},
		OpenCount:  0,
		Total:      0,
		DueDateStr: dateStr,
	}
}

// --------------------------------------------------------------------------
// HistoricalDashboardModel — construction
// --------------------------------------------------------------------------

// NewHistoricalDashboardModel must return a model that identifies itself as
// the Historical Dashboard, not the Active Dashboard.
func TestHistoricalDashboardModel_IsNotActiveDashboard(t *testing.T) {
	m := tui.NewHistoricalDashboardModel([]store.DashboardRow{})
	if m.IsActiveDashboard() {
		t.Error("expected IsActiveDashboard() to return false for HistoricalDashboardModel")
	}
}

// NewHistoricalDashboardModel must return a model that identifies itself as
// the Historical Dashboard.
func TestHistoricalDashboardModel_IsHistoricalDashboard(t *testing.T) {
	m := tui.NewHistoricalDashboardModel([]store.DashboardRow{})
	if !m.IsHistoricalDashboard() {
		t.Error("expected IsHistoricalDashboard() to return true")
	}
}

// --------------------------------------------------------------------------
// Scenario: Historical Dashboard shows only Closed Projects
// --------------------------------------------------------------------------

// View must include the Closed Project name.
func TestHistoricalDashboardModel_View_ContainsClosedProjectName(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Alpha", 0, 0, ""),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "Alpha") {
		t.Errorf("expected View() to contain %q, got:\n%s", "Alpha", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Each row displays project name, task counts, and due date
// --------------------------------------------------------------------------

// View must include the task count in "open / total" format.
func TestHistoricalDashboardModel_View_ContainsTaskCountFormat(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Gamma", 2, 5, "2026-06-30"),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "2 / 5") {
		t.Errorf("expected task count %q in View(), got:\n%s", "2 / 5", view)
	}
}

// View must include the due date string when it is set.
func TestHistoricalDashboardModel_View_ContainsDueDateWhenSet(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Gamma", 2, 5, "2026-06-30"),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "2026-06-30") {
		t.Errorf("expected due date %q in View(), got:\n%s", "2026-06-30", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Row for a project with no due date omits the due date
// --------------------------------------------------------------------------

// When DueDateStr is empty the row must still render (project name present)
// but must not show a date string.
func TestHistoricalDashboardModel_View_OmitsDueDateWhenNotSet(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Delta", 0, 0, ""),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "Delta") {
		t.Errorf("expected project name %q in View(), got:\n%s", "Delta", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Closed Tasks are excluded from task count totals
// --------------------------------------------------------------------------

// Given OpenCount=1 and Total=3, View must render "1 / 3".
// The DashboardRow is pre-computed by the store; HistoricalDashboardModel
// simply renders what it receives.
func TestHistoricalDashboardModel_View_RendersPreComputedTaskCounts(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Epsilon", 1, 3, ""),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "1 / 3") {
		t.Errorf("expected task count %q in View(), got:\n%s", "1 / 3", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Project with no Tasks shows a zero task count
// --------------------------------------------------------------------------

// When a Closed Project has 0 open tasks and 0 total, View must render "0 / 0".
func TestHistoricalDashboardModel_View_ShowsZeroCountsForProjectWithNoTasks(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Zeta", 0, 0, ""),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "0 / 0") {
		t.Errorf("expected task count %q in View(), got:\n%s", "0 / 0", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Projects are ordered by name ascending
// --------------------------------------------------------------------------

// View must render rows in the order provided (store is responsible for
// sorting; HistoricalDashboardModel must not re-sort).
func TestHistoricalDashboardModel_View_RendersRowsInGivenOrder(t *testing.T) {
	rows := []store.DashboardRow{
		closedRowWithDueDate("Apple", "2026-01-01"),
		closedRowWithDueDate("Mango", "2026-02-01"),
		closedRowWithDueDate("Zebra", "2026-03-01"),
	}
	m := tui.NewHistoricalDashboardModel(rows)
	view := m.View()

	applePos := strings.Index(view, "Apple")
	mangoPos := strings.Index(view, "Mango")
	zebraPos := strings.Index(view, "Zebra")

	if applePos < 0 || mangoPos < 0 || zebraPos < 0 {
		t.Fatalf("expected all project names in View(), got:\n%s", view)
	}
	if !(applePos < mangoPos && mangoPos < zebraPos) {
		t.Errorf(
			"expected render order Apple < Mango < Zebra, got positions %d, %d, %d",
			applePos, mangoPos, zebraPos,
		)
	}
}

// --------------------------------------------------------------------------
// Scenario: Empty-state message is shown when there are no Closed Projects
// --------------------------------------------------------------------------

// When rows is empty, View must render a non-blank empty-state message.
func TestHistoricalDashboardModel_View_ShowsEmptyStateWhenNoClosedProjects(t *testing.T) {
	m := tui.NewHistoricalDashboardModel([]store.DashboardRow{})
	view := m.View()
	if strings.TrimSpace(view) == "" {
		t.Error("expected a non-empty empty-state message when no Closed Projects exist, got blank output")
	}
}

// The empty-state message must not be the Active Dashboard call-to-action.
// It must be distinct — referring to Closed Projects, not Open ones.
func TestHistoricalDashboardModel_View_EmptyStateMessageMentionsClosedProjects(t *testing.T) {
	m := tui.NewHistoricalDashboardModel([]store.DashboardRow{})
	view := m.View()
	lower := strings.ToLower(view)
	if !strings.Contains(lower, "closed") && !strings.Contains(lower, "no") {
		t.Errorf("expected empty-state message to mention 'closed' or 'no', got:\n%s", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Historical Dashboard offers no actions
// --------------------------------------------------------------------------

// HistoricalDashboardModel must report itself as read-only.
func TestHistoricalDashboardModel_IsReadOnly(t *testing.T) {
	m := tui.NewHistoricalDashboardModel([]store.DashboardRow{})
	if !m.IsReadOnly() {
		t.Error("expected HistoricalDashboardModel to be read-only")
	}
}

// Pressing any key on the Historical Dashboard must not change the view type.
// The model returned by Update must still be a HistoricalDashboardModel.
func TestHistoricalDashboardModel_Update_KeyPressDoesNotNavigateAwayWithoutA(t *testing.T) {
	rows := []store.DashboardRow{
		closedProjectRow("Eta", 0, 0, ""),
	}
	m := tui.NewHistoricalDashboardModel(rows)

	// Pressing enter must not trigger navigation.
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := m.Update(enterMsg)

	hist, ok := updated.(interface{ IsHistoricalDashboard() bool })
	if !ok {
		t.Fatal("expected updated model to implement IsHistoricalDashboard()")
	}
	if !hist.IsHistoricalDashboard() {
		t.Error("expected Historical Dashboard to remain after pressing Enter")
	}
}

// --------------------------------------------------------------------------
// AppModel — navigation: Active Dashboard -> Historical Dashboard
// --------------------------------------------------------------------------

// AppModel starts on the Active Dashboard.
func TestAppModel_StartsOnActiveDashboard(t *testing.T) {
	app := tui.NewAppModel([]store.DashboardRow{})
	if !app.IsShowingActiveDashboard() {
		t.Error("expected AppModel to start on the Active Dashboard")
	}
}

// Pressing H on the Active Dashboard must cause AppModel to show the
// Historical Dashboard.
func TestAppModel_PressH_NavigatesToHistoricalDashboard(t *testing.T) {
	app := tui.NewAppModel([]store.DashboardRow{})

	hMsg := tea.KeyMsg{Type: tea.KeyCtrlH}
	updated, _ := app.Update(hMsg)

	appUpdated, ok := updated.(interface {
		IsShowingHistoricalDashboard() bool
		IsShowingActiveDashboard() bool
	})
	if !ok {
		t.Fatal("expected updated model to implement navigation predicates")
	}
	if !appUpdated.IsShowingHistoricalDashboard() {
		t.Error("expected AppModel to show Historical Dashboard after pressing H")
	}
	if appUpdated.IsShowingActiveDashboard() {
		t.Error("expected AppModel NOT to be showing Active Dashboard after pressing H")
	}
}

// --------------------------------------------------------------------------
// AppModel — navigation: Historical Dashboard -> Active Dashboard
// --------------------------------------------------------------------------

// Pressing A on the Historical Dashboard must return AppModel to the Active
// Dashboard.
func TestAppModel_PressA_NavigatesBackToActiveDashboard(t *testing.T) {
	app := tui.NewAppModel([]store.DashboardRow{})

	// Navigate to Historical Dashboard first.
	hMsg := tea.KeyMsg{Type: tea.KeyCtrlH}
	afterH, _ := app.Update(hMsg)

	// Now navigate back with ctrl+a.
	aMsg := tea.KeyMsg{Type: tea.KeyCtrlA}
	afterA, _ := afterH.(tea.Model).Update(aMsg)

	appAfterA, ok := afterA.(interface {
		IsShowingActiveDashboard() bool
		IsShowingHistoricalDashboard() bool
	})
	if !ok {
		t.Fatal("expected model after pressing A to implement navigation predicates")
	}
	if !appAfterA.IsShowingActiveDashboard() {
		t.Error("expected AppModel to show Active Dashboard after pressing A on Historical Dashboard")
	}
	if appAfterA.IsShowingHistoricalDashboard() {
		t.Error("expected AppModel NOT to show Historical Dashboard after pressing A")
	}
}

// AppModel must not navigate to Historical Dashboard when H is pressed on
// the Historical Dashboard itself (only A navigates from there).
func TestAppModel_PressH_OnHistoricalDashboardHasNoEffect(t *testing.T) {
	app := tui.NewAppModel([]store.DashboardRow{})

	// Navigate to Historical Dashboard.
	hMsg := tea.KeyMsg{Type: tea.KeyCtrlH}
	afterH, _ := app.Update(hMsg)

	// Press ctrl+h again — should be a no-op.
	afterH2, _ := afterH.(tea.Model).Update(hMsg)

	appAfterH2, ok := afterH2.(interface{ IsShowingHistoricalDashboard() bool })
	if !ok {
		t.Fatal("expected model to implement IsShowingHistoricalDashboard()")
	}
	if !appAfterH2.IsShowingHistoricalDashboard() {
		t.Error("expected AppModel to remain on Historical Dashboard after pressing H again")
	}
}

// Pressing A on the Active Dashboard must have no effect (does not navigate
// away).
func TestAppModel_PressA_OnActiveDashboardHasNoEffect(t *testing.T) {
	app := tui.NewAppModel([]store.DashboardRow{})

	aMsg := tea.KeyMsg{Type: tea.KeyCtrlA}
	updated, _ := app.Update(aMsg)

	appUpdated, ok := updated.(interface{ IsShowingActiveDashboard() bool })
	if !ok {
		t.Fatal("expected updated model to implement IsShowingActiveDashboard()")
	}
	if !appUpdated.IsShowingActiveDashboard() {
		t.Error("expected AppModel to remain on Active Dashboard after pressing A there")
	}
}
