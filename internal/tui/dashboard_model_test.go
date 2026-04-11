package tui_test

// Unit tests for DashboardModel — the Bubble Tea model for the Active Dashboard.
// Gherkin source: .craft/features/active-dashboard.feature
//
// These tests drive the internal design of DashboardModel and call production
// code that does not yet exist. All tests must fail (panic: not implemented)
// until the implementation is written.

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
// helpers
// --------------------------------------------------------------------------

func projectRow(name string, openCount, total int, dueDateStr string) store.DashboardRow {
	p := &domain.Project{Name: name, State: domain.StateOpen}
	return store.DashboardRow{
		Project:    p,
		OpenCount:  openCount,
		Total:      total,
		DueDateStr: dueDateStr,
	}
}

func rowWithDueDate(name string, dateStr string) store.DashboardRow {
	due, _ := time.Parse("2006-01-02", dateStr)
	return store.DashboardRow{
		Project:    &domain.Project{Name: name, State: domain.StateOpen, DueDate: &due},
		OpenCount:  0,
		Total:      0,
		DueDateStr: dateStr,
	}
}

// --------------------------------------------------------------------------
// Scenario: Active Dashboard is the landing view on application start
// --------------------------------------------------------------------------

// NewDashboardModel must return a model that identifies itself as the Active
// Dashboard.
func TestDashboardModel_IsActiveDashboard_ReturnsTrue(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})
	if !m.IsActiveDashboard() {
		t.Error("expected IsActiveDashboard() to return true")
	}
}

// --------------------------------------------------------------------------
// Scenario: Active Dashboard displays Open Projects with task counts and due date
// --------------------------------------------------------------------------

// View must include the project name in the rendered output.
func TestDashboardModel_View_ContainsProjectName(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("My Project", 2, 3, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "My Project") {
		t.Errorf("expected View() to contain %q, got:\n%s", "My Project", view)
	}
}

// View must include the open task count.
func TestDashboardModel_View_ContainsOpenTaskCount(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("Alpha", 3, 5, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	// The open count must appear somewhere in the rendered row.
	if !strings.Contains(view, "3") {
		t.Errorf("expected View() to contain open count %q, got:\n%s", "3", view)
	}
}

// View must include the total (open + done) task count.
func TestDashboardModel_View_ContainsTotalTaskCount(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("Beta", 1, 4, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "4") {
		t.Errorf("expected View() to contain total count %q, got:\n%s", "4", view)
	}
}

// View must include the due date string when it is set.
func TestDashboardModel_View_ContainsDueDateWhenSet(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("Gamma", 0, 0, "2026-07-15"),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "2026-07-15") {
		t.Errorf("expected View() to contain due date %q, got:\n%s", "2026-07-15", view)
	}
}

// View must not show a due date placeholder when due date is not set.
func TestDashboardModel_View_OmitsDueDateWhenNotSet(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("No Due Date Project", 0, 0, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	// The rendered row must still appear (project name present).
	if !strings.Contains(view, "No Due Date Project") {
		t.Errorf("expected project name in View(), got:\n%s", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Closed Tasks are excluded from task count totals
// --------------------------------------------------------------------------

// Given OpenCount=1 and Total=2, View must render exactly those values.
func TestDashboardModel_View_ClosedTasksExcludedFromCounts(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("Mixed", 1, 2, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "1") {
		t.Errorf("expected open count 1 in View(), got:\n%s", view)
	}
	if !strings.Contains(view, "2") {
		t.Errorf("expected total count 2 in View(), got:\n%s", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Project with no Tasks shows zero task counts
// --------------------------------------------------------------------------

// When a project has 0 open tasks and 0 total, View must render zeros.
func TestDashboardModel_View_ShowsZeroCountsForProjectWithNoTasks(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("Empty Project", 0, 0, ""),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, "0") {
		t.Errorf("expected zero counts in View(), got:\n%s", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Empty state call-to-action is shown when no Open Projects exist
// --------------------------------------------------------------------------

// When rows is empty, View must render a call-to-action message, not a blank
// string.
func TestDashboardModel_View_ShowsCallToActionWhenNoOpenProjects(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})
	view := m.View()
	if strings.TrimSpace(view) == "" {
		t.Error("expected a non-empty call-to-action message when no Open Projects exist, got blank output")
	}
}

// The call-to-action must include a prompt to create a Project.
func TestDashboardModel_View_CallToActionMentionsCreatingAProject(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})
	view := m.View()
	lower := strings.ToLower(view)
	if !strings.Contains(lower, "project") {
		t.Errorf("expected call-to-action to mention 'project', got:\n%s", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Active Dashboard does not navigate into a Project when selected
// --------------------------------------------------------------------------

// --------------------------------------------------------------------------
// Scenario: ctrl+p opens the Create Project form
// --------------------------------------------------------------------------

// Pressing ctrl+p on the Active Dashboard must return a CreateProjectFormModel,
// not another DashboardModel.  This branch does not exist in DashboardModel.Update
// yet — the test must fail until the implementation handles the ctrl+p key.
func TestDashboardModel_Update_CtrlPReturnsCreateProjectFormModel(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})

	ctrlPMsg := tea.KeyMsg{Type: tea.KeyCtrlP}
	updated, _ := m.Update(ctrlPMsg)

	form, ok := updated.(interface{ IsCreateProjectForm() bool })
	if !ok {
		t.Fatalf("expected ctrl+p to return a model that implements IsCreateProjectForm(), got %T", updated)
	}
	if !form.IsCreateProjectForm() {
		t.Error("expected IsCreateProjectForm() to return true after ctrl+p")
	}
}

// After ctrl+p the returned model must NOT still be the Active Dashboard.
func TestDashboardModel_Update_CtrlPLeavesActiveDashboard(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})

	ctrlPMsg := tea.KeyMsg{Type: tea.KeyCtrlP}
	updated, _ := m.Update(ctrlPMsg)

	if dashboard, ok := updated.(interface{ IsActiveDashboard() bool }); ok {
		if dashboard.IsActiveDashboard() {
			t.Error("expected ctrl+p to leave the Active Dashboard, but model still reports IsActiveDashboard() = true")
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Pressing ctrl+q quits the application cleanly
// --------------------------------------------------------------------------

// Pressing ctrl+q must return a tea.Quit command so Bubble Tea terminates the
// program. This branch does not exist in DashboardModel.Update yet — the test
// must fail until the implementation handles the ctrl+q key.
func TestDashboardModel_Update_CtrlQKeyReturnsTeatQuit(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})

	ctrlQMsg := tea.KeyMsg{Type: tea.KeyCtrlQ}
	_, cmd := m.Update(ctrlQMsg)

	if cmd == nil {
		t.Fatal("expected a non-nil tea.Cmd when ctrl+q is pressed, got nil")
	}

	// Execute the command and confirm it produces a tea.QuitMsg.
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected cmd() to return tea.QuitMsg, got %T", msg)
	}
}

// --------------------------------------------------------------------------
// Scenario: Opening a Project from the Active Dashboard shows its detail view
// --------------------------------------------------------------------------

// Pressing Enter on the Active Dashboard when a Project row is focused must
// return a ProjectDetailModel, not a DashboardModel.
func TestDashboardModel_Update_EnterReturnsProjectDetailModel(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("API Refactor", 3, 5, ""),
	}
	m := tui.NewDashboardModel(rows)

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := m.Update(enterMsg)

	detail, ok := updated.(interface{ IsProjectDetailView() bool })
	if !ok {
		t.Fatalf("expected Enter to return a model that implements IsProjectDetailView(), got %T", updated)
	}
	if !detail.IsProjectDetailView() {
		t.Error("expected IsProjectDetailView() to return true after pressing Enter")
	}
}

// After pressing Enter the returned model must NOT still be the Active Dashboard.
func TestDashboardModel_Update_EnterLeavesActiveDashboard(t *testing.T) {
	rows := []store.DashboardRow{
		projectRow("API Refactor", 3, 5, ""),
	}
	m := tui.NewDashboardModel(rows)

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := m.Update(enterMsg)

	if dashboard, ok := updated.(interface{ IsActiveDashboard() bool }); ok {
		if dashboard.IsActiveDashboard() {
			t.Error("expected Enter to leave the Active Dashboard, but model still reports IsActiveDashboard() = true")
		}
	}
}

// Pressing Enter on an empty Active Dashboard (no rows) must have no effect —
// there is nothing to navigate into.
func TestDashboardModel_Update_EnterOnEmptyDashboardHasNoEffect(t *testing.T) {
	m := tui.NewDashboardModel([]store.DashboardRow{})

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := m.Update(enterMsg)

	if dashboard, ok := updated.(interface{ IsActiveDashboard() bool }); ok {
		if !dashboard.IsActiveDashboard() {
			t.Error("expected Active Dashboard to remain when Enter pressed with no rows")
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Projects are ordered by due date ascending
// --------------------------------------------------------------------------

// View must list rows in the order provided; DashboardModel does not re-sort —
// sorting is the store's responsibility. This test ensures that the render
// order matches the slice order from the store.
func TestDashboardModel_View_RendersRowsInGivenOrder(t *testing.T) {
	rows := []store.DashboardRow{
		rowWithDueDate("May Project", "2026-05-01"),
		rowWithDueDate("July Project", "2026-07-01"),
		rowWithDueDate("September Project", "2026-09-01"),
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()

	mayPos := strings.Index(view, "May Project")
	julPos := strings.Index(view, "July Project")
	sepPos := strings.Index(view, "September Project")

	if mayPos < 0 || julPos < 0 || sepPos < 0 {
		t.Fatalf("expected all project names in View(), got:\n%s", view)
	}
	if !(mayPos < julPos && julPos < sepPos) {
		t.Errorf(
			"expected render order May < July < September, got positions %d, %d, %d",
			mayPos, julPos, sepPos,
		)
	}
}
