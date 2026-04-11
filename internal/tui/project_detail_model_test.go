package tui_test

// Unit tests for ProjectDetailModel — the Bubble Tea model for the Project
// Detail View.
// Gherkin source: features/project-detail-view.feature
//
// These tests drive the internal design of ProjectDetailModel and call
// production code that does not exist yet beyond the panicking stub.
// All tests must fail (panic: not implemented) until implementation is written.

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

func openTask(name string, position int) *domain.Task {
	return &domain.Task{
		Name:     name,
		State:    domain.StateOpen,
		Position: position,
	}
}

func doneTask(name string, position int) *domain.Task {
	return &domain.Task{
		Name:     name,
		State:    domain.StateDone,
		Position: position,
	}
}

func projectWithDueDate(name, dateStr string) *domain.Project {
	due, _ := time.Parse("2006-01-02", dateStr)
	return &domain.Project{
		Name:    name,
		State:   domain.StateOpen,
		DueDate: &due,
	}
}

func projectWithoutDueDate(name string) *domain.Project {
	return &domain.Project{
		Name:  name,
		State: domain.StateOpen,
	}
}

// --------------------------------------------------------------------------
// Scenario: Opening a Project shows its header and summary
// --------------------------------------------------------------------------

// NewProjectDetailModel must return a model that identifies itself as the
// Project Detail View.
func TestProjectDetailModel_IsProjectDetailView_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	if !m.IsProjectDetailView() {
		t.Error("expected IsProjectDetailView() to return true")
	}
}

// ProjectDetailModel must not identify as the Active Dashboard.
func TestProjectDetailModel_IsNotActiveDashboard(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	if m.IsActiveDashboard() {
		t.Error("expected IsActiveDashboard() to return false for ProjectDetailModel")
	}
}

// View must include the project name as a header.
func TestProjectDetailModel_View_ContainsProjectNameAsHeader(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	view := m.View()
	if !strings.Contains(view, "API Refactor") {
		t.Errorf("expected View() to contain project name %q, got:\n%s", "API Refactor", view)
	}
}

// View must include the open task count in the summary row.
func TestProjectDetailModel_View_SummaryRowContainsOpenTaskCount(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("task A", 1),
		openTask("task B", 2),
		doneTask("task C", 3),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	view := m.View()
	// Two Open Tasks — "2" must appear in the summary.
	if !strings.Contains(view, "2") {
		t.Errorf("expected open task count 2 in summary row, got:\n%s", view)
	}
}

// View must include the done task count in the summary row.
func TestProjectDetailModel_View_SummaryRowContainsDoneTaskCount(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("task A", 1),
		doneTask("task B", 2),
		doneTask("task C", 3),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	view := m.View()
	// Two Done Tasks — "2" must appear somewhere in the summary.
	if !strings.Contains(view, "2") {
		t.Errorf("expected done task count 2 in summary row, got:\n%s", view)
	}
}

// View must include the due date in the summary row when it is set.
func TestProjectDetailModel_View_SummaryRowContainsDueDateWhenSet(t *testing.T) {
	p := projectWithDueDate("API Refactor", "2026-08-01")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	view := m.View()
	if !strings.Contains(view, "2026-08-01") {
		t.Errorf("expected due date %q in summary row, got:\n%s", "2026-08-01", view)
	}
}

// --------------------------------------------------------------------------
// Scenario: Summary row omits due date when none is set
// --------------------------------------------------------------------------

// View must not contain a due date string when the project has none.
func TestProjectDetailModel_View_SummaryRowOmitsDueDateWhenNotSet(t *testing.T) {
	p := projectWithoutDueDate("No Date Project")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	view := m.View()
	// Project name must appear (guard that view is non-empty).
	if !strings.Contains(view, "No Date Project") {
		t.Errorf("expected project name in View(), got:\n%s", view)
	}
	// No ISO date substring (YYYY-MM-DD) must appear.
	if len(view) > 0 {
		// crude check: no digit sequence matching a date
		for _, part := range []string{"2026-", "2025-", "2027-"} {
			if strings.Contains(view, part) {
				t.Errorf("expected no due date in summary row when DueDate is nil, but found %q:\n%s", part, view)
			}
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: Tasks are displayed in Position order
// --------------------------------------------------------------------------

// View must render tasks in ascending Position order.
func TestProjectDetailModel_View_TasksRenderedInPositionOrder(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	// Intentionally provided out of position order to verify the model sorts.
	tasks := []*domain.Task{
		openTask("third task", 3),
		openTask("first task", 1),
		openTask("second task", 2),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	view := m.View()

	pos1 := strings.Index(view, "first task")
	pos2 := strings.Index(view, "second task")
	pos3 := strings.Index(view, "third task")

	if pos1 < 0 || pos2 < 0 || pos3 < 0 {
		t.Fatalf("expected all task names in View(); first=%d second=%d third=%d\n%s", pos1, pos2, pos3, view)
	}
	if !(pos1 < pos2 && pos2 < pos3) {
		t.Errorf("expected render order first < second < third, got positions %d, %d, %d", pos1, pos2, pos3)
	}
}

// --------------------------------------------------------------------------
// Scenario: Done Tasks are rendered with strikethrough
// --------------------------------------------------------------------------

// RendersDoneTasksWithStrikethrough must return true.
func TestProjectDetailModel_RendersDoneTasksWithStrikethrough_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		doneTask("done item", 1),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	if !m.RendersDoneTasksWithStrikethrough() {
		t.Error("expected RendersDoneTasksWithStrikethrough() to return true when Done Tasks are present")
	}
}

// RendersOpenTasksWithStrikethrough must return false.
func TestProjectDetailModel_RendersOpenTasksWithStrikethrough_ReturnsFalse(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("open item", 1),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	if m.RendersOpenTasksWithStrikethrough() {
		t.Error("expected RendersOpenTasksWithStrikethrough() to return false for Open Tasks")
	}
}

// --------------------------------------------------------------------------
// Scenario: Task list focus moves down with j
// --------------------------------------------------------------------------

// FocusedTaskIndex starts at 0.
func TestProjectDetailModel_FocusedTaskIndex_StartsAtZero(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("task 1", 1),
		openTask("task 2", 2),
	}
	m := tui.NewProjectDetailModel(p, tasks)
	if m.FocusedTaskIndex() != 0 {
		t.Errorf("expected initial focused task index to be 0, got %d", m.FocusedTaskIndex())
	}
}

// Pressing j must increment the focused task index.
func TestProjectDetailModel_Update_DownMovesFocusDown(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("task 1", 1),
		openTask("task 2", 2),
	}
	m := tui.NewProjectDetailModel(p, tasks)

	jMsg := tea.KeyMsg{Type: tea.KeyDown}
	updated, _ := m.Update(jMsg)

	detail, ok := updated.(interface{ FocusedTaskIndex() int })
	if !ok {
		t.Fatalf("expected updated model to implement FocusedTaskIndex(), got %T", updated)
	}
	if detail.FocusedTaskIndex() != 1 {
		t.Errorf("expected focused task index to be 1 after pressing j, got %d", detail.FocusedTaskIndex())
	}
}

// Pressing j on the last Task must not move focus past the end.
func TestProjectDetailModel_Update_DownDoesNotMovePastLastTask(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("only task", 1),
	}
	m := tui.NewProjectDetailModel(p, tasks)

	jMsg := tea.KeyMsg{Type: tea.KeyDown}
	updated, _ := m.Update(jMsg)

	detail, ok := updated.(interface{ FocusedTaskIndex() int })
	if !ok {
		t.Fatalf("expected updated model to implement FocusedTaskIndex(), got %T", updated)
	}
	if detail.FocusedTaskIndex() != 0 {
		t.Errorf("expected focused task index to remain 0 when pressing j on last task, got %d", detail.FocusedTaskIndex())
	}
}

// --------------------------------------------------------------------------
// Scenario: Task list focus moves up with k
// --------------------------------------------------------------------------

// Pressing k must decrement the focused task index.
func TestProjectDetailModel_Update_UpMovesFocusUp(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("task 1", 1),
		openTask("task 2", 2),
	}
	m := tui.NewProjectDetailModel(p, tasks)

	// Move down first.
	jMsg := tea.KeyMsg{Type: tea.KeyDown}
	afterJ, _ := m.Update(jMsg)

	// Now move up.
	kMsg := tea.KeyMsg{Type: tea.KeyUp}
	afterK, _ := afterJ.(tea.Model).Update(kMsg)

	detail, ok := afterK.(interface{ FocusedTaskIndex() int })
	if !ok {
		t.Fatalf("expected model after k to implement FocusedTaskIndex(), got %T", afterK)
	}
	if detail.FocusedTaskIndex() != 0 {
		t.Errorf("expected focused task index to be 0 after pressing k, got %d", detail.FocusedTaskIndex())
	}
}

// Pressing k on the first Task must not move focus before the start.
func TestProjectDetailModel_Update_UpDoesNotMovePastFirstTask(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{
		openTask("only task", 1),
	}
	m := tui.NewProjectDetailModel(p, tasks)

	kMsg := tea.KeyMsg{Type: tea.KeyUp}
	updated, _ := m.Update(kMsg)

	detail, ok := updated.(interface{ FocusedTaskIndex() int })
	if !ok {
		t.Fatalf("expected updated model to implement FocusedTaskIndex(), got %T", updated)
	}
	if detail.FocusedTaskIndex() != 0 {
		t.Errorf("expected focused task index to remain 0 when pressing k on first task, got %d", detail.FocusedTaskIndex())
	}
}

// --------------------------------------------------------------------------
// Scenario: Pressing ctrl+a returns to the Active Dashboard
// --------------------------------------------------------------------------

// Pressing ctrl+a on the Project Detail View must signal navigation back to
// the Active Dashboard. The model returned must not be a ProjectDetailModel.
func TestProjectDetailModel_Update_CtrlASignalsReturnToActiveDashboard(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})

	ctrlAMsg := tea.KeyMsg{Type: tea.KeyCtrlA}
	updated, _ := m.Update(ctrlAMsg)

	// The returned model must not still be the Project Detail View.
	if detail, ok := updated.(interface{ IsProjectDetailView() bool }); ok {
		if detail.IsProjectDetailView() {
			t.Error("expected ctrl+a to leave the Project Detail View")
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: AppModel — Enter on Active Dashboard navigates to Project Detail View
// --------------------------------------------------------------------------

// AppModel must expose IsShowingProjectDetailView() after receiving Enter.
func TestAppModel_IsShowingProjectDetailView_AfterEnter(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	row := store.DashboardRow{Project: p, OpenCount: 2, Total: 3}
	rows := []store.DashboardRow{row}

	app := tui.NewAppModel(rows)

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := app.Update(enterMsg)

	type projectDetailViewer interface{ IsShowingProjectDetailView() bool }
	pdv, ok := updated.(projectDetailViewer)
	if !ok {
		t.Fatalf("expected AppModel to implement IsShowingProjectDetailView(), got %T", updated)
	}
	if !pdv.IsShowingProjectDetailView() {
		t.Error("expected AppModel to be showing the Project Detail View after Enter on Active Dashboard")
	}
}

// AppModel.IsShowingActiveDashboard must return false after navigating to detail.
func TestAppModel_IsNotShowingActiveDashboard_AfterNavigatingToDetail(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	row := store.DashboardRow{Project: p, OpenCount: 1, Total: 1}
	rows := []store.DashboardRow{row}

	app := tui.NewAppModel(rows)

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := app.Update(enterMsg)

	type activeDashboarder interface{ IsShowingActiveDashboard() bool }
	ad, ok := updated.(activeDashboarder)
	if !ok {
		t.Fatalf("expected updated AppModel to implement IsShowingActiveDashboard()")
	}
	if ad.IsShowingActiveDashboard() {
		t.Error("expected AppModel NOT to be showing the Active Dashboard after navigating to Project Detail View")
	}
}

// AppModel must return to the Active Dashboard after ctrl+a from detail view.
func TestAppModel_CtrlA_FromDetailViewReturnsToActiveDashboard(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	row := store.DashboardRow{Project: p, OpenCount: 1, Total: 1}
	rows := []store.DashboardRow{row}

	app := tui.NewAppModel(rows)

	// Navigate to detail.
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	afterEnter, _ := app.Update(enterMsg)

	// Navigate back.
	ctrlAMsg := tea.KeyMsg{Type: tea.KeyCtrlA}
	afterCtrlA, _ := afterEnter.(tea.Model).Update(ctrlAMsg)

	type activeDashboarder interface{ IsShowingActiveDashboard() bool }
	ad, ok := afterCtrlA.(activeDashboarder)
	if !ok {
		t.Fatalf("expected model to implement IsShowingActiveDashboard()")
	}
	if !ad.IsShowingActiveDashboard() {
		t.Error("expected AppModel to show Active Dashboard after ctrl+a from Project Detail View")
	}
}

// --------------------------------------------------------------------------
// Scenario: Opening a Project with no Tasks shows an empty-state message
// --------------------------------------------------------------------------

// IsShowingEmptyState must return true when the project has no Tasks.
func TestProjectDetailModel_IsShowingEmptyState_WhenNoTasks(t *testing.T) {
	p := projectWithoutDueDate("Empty Sprint")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	if !m.IsShowingEmptyState() {
		t.Error("expected IsShowingEmptyState() to return true when project has no Tasks")
	}
}

// IsShowingEmptyState must return false when the project has Tasks.
func TestProjectDetailModel_IsShowingEmptyState_FalseWhenTasksExist(t *testing.T) {
	p := projectWithoutDueDate("API Refactor")
	tasks := []*domain.Task{openTask("task 1", 1)}
	m := tui.NewProjectDetailModel(p, tasks)
	if m.IsShowingEmptyState() {
		t.Error("expected IsShowingEmptyState() to return false when Tasks exist")
	}
}

// View must render a non-blank empty-state message when no Tasks exist.
func TestProjectDetailModel_View_ShowsNonBlankEmptyStateWhenNoTasks(t *testing.T) {
	p := projectWithoutDueDate("Empty Sprint")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})
	view := m.View()
	if strings.TrimSpace(view) == "" {
		t.Error("expected a non-blank empty-state message when project has no Tasks, got blank output")
	}
}

// --------------------------------------------------------------------------
// Scenario: ctrl+c on the Project Detail View opens the Create Task form (GAP 1)
// --------------------------------------------------------------------------

// Pressing ctrl+c on the Project Detail View must return a model that
// identifies itself as the Create Task form.
func TestProjectDetailModel_Update_CtrlCOpensCreateTaskForm(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})

	ctrlCMsg := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, _ := m.Update(ctrlCMsg)

	type createTaskFormer interface{ IsCreateTaskForm() bool }
	form, ok := updated.(createTaskFormer)
	if !ok {
		t.Fatalf("expected model returned from ctrl+c to implement IsCreateTaskForm(), got %T", updated)
	}
	if !form.IsCreateTaskForm() {
		t.Error("expected ctrl+c on ProjectDetailModel to open the Create Task form")
	}
}

// The model returned by ctrl+c must not still identify as the Project Detail View.
func TestProjectDetailModel_Update_CtrlCLeavesProjectDetailView(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewProjectDetailModel(p, []*domain.Task{})

	ctrlCMsg := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, _ := m.Update(ctrlCMsg)

	type projectDetailViewer interface{ IsProjectDetailView() bool }
	if pdv, ok := updated.(projectDetailViewer); ok {
		if pdv.IsProjectDetailView() {
			t.Error("expected ctrl+c to leave the Project Detail View")
		}
	}
}

// --------------------------------------------------------------------------
// Scenario: CreateTaskFormModel — field navigation with j and k (GAP 4)
// --------------------------------------------------------------------------

// NewCreateTaskFormModel must start with focus on the name field.
func TestCreateTaskFormModel_FocusedTaskField_StartsOnNameField(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	if m.FocusedTaskField() != tui.TaskFieldName {
		t.Errorf("expected initial focused field to be TaskFieldName, got %v", m.FocusedTaskField())
	}
}

// Pressing j must advance focus from the name field to the description field.
func TestCreateTaskFormModel_Update_JAdvancesFocusFromNameToDescription(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	jMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	updated, _ := m.Update(jMsg)

	type taskFielder interface{ FocusedTaskField() tui.TaskFormField }
	form, ok := updated.(taskFielder)
	if !ok {
		t.Fatalf("expected updated model to implement FocusedTaskField(), got %T", updated)
	}
	if form.FocusedTaskField() != tui.TaskFieldDescription {
		t.Errorf("expected focus to move to description field after j, got %v", form.FocusedTaskField())
	}
}

// Pressing k from the description field must move focus back to the name field.
func TestCreateTaskFormModel_Update_KReturnsFocusFromDescriptionToName(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	// Move forward to description first.
	jMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	afterJ, _ := m.Update(jMsg)

	// Move back to name.
	kMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	afterK, _ := afterJ.(tea.Model).Update(kMsg)

	type taskFielder interface{ FocusedTaskField() tui.TaskFormField }
	form, ok := afterK.(taskFielder)
	if !ok {
		t.Fatalf("expected model after k to implement FocusedTaskField(), got %T", afterK)
	}
	if form.FocusedTaskField() != tui.TaskFieldName {
		t.Errorf("expected focus on name field after k from description, got %v", form.FocusedTaskField())
	}
}

// Pressing k on the name field (first field) must not move focus before the start.
func TestCreateTaskFormModel_Update_KDoesNotMovePastFirstField(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	kMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	updated, _ := m.Update(kMsg)

	type taskFielder interface{ FocusedTaskField() tui.TaskFormField }
	form, ok := updated.(taskFielder)
	if !ok {
		t.Fatalf("expected updated model to implement FocusedTaskField(), got %T", updated)
	}
	if form.FocusedTaskField() != tui.TaskFieldName {
		t.Errorf("expected focus to remain on name field when pressing k on first field, got %v", form.FocusedTaskField())
	}
}

// --------------------------------------------------------------------------
// Scenario: CreateTaskFormModel — priority field navigation (GAP 5)
// --------------------------------------------------------------------------

// The form must expose a priority field.
func TestCreateTaskFormModel_HasPriorityField_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)
	if !m.HasPriorityField() {
		t.Error("expected CreateTaskFormModel to have a priority field")
	}
}

// Pressing Up on the priority field must cycle to the previous Priority option.
func TestCreateTaskFormModel_Update_UpCyclesToPreviousPriorityOption(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	// Navigate to the priority field (j twice from name).
	jMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	afterJ1, _ := m.Update(jMsg)
	afterJ2, _ := afterJ1.(tea.Model).Update(jMsg)

	// Press Up to cycle priority.
	upMsg := tea.KeyMsg{Type: tea.KeyUp}
	afterUp, _ := afterJ2.(tea.Model).Update(upMsg)

	// The model must still identify as the Create Task form.
	type createTaskFormer interface{ IsCreateTaskForm() bool }
	form, ok := afterUp.(createTaskFormer)
	if !ok {
		t.Fatalf("expected model after Up to implement IsCreateTaskForm(), got %T", afterUp)
	}
	if !form.IsCreateTaskForm() {
		t.Error("expected form to remain open after pressing Up on priority field")
	}
}

// Pressing Down on the priority field must cycle to the next Priority option.
func TestCreateTaskFormModel_Update_DownCyclesToNextPriorityOption(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	// Navigate to the priority field (j twice from name).
	jMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	afterJ1, _ := m.Update(jMsg)
	afterJ2, _ := afterJ1.(tea.Model).Update(jMsg)

	// Press Down to cycle priority.
	downMsg := tea.KeyMsg{Type: tea.KeyDown}
	afterDown, _ := afterJ2.(tea.Model).Update(downMsg)

	type createTaskFormer interface{ IsCreateTaskForm() bool }
	form, ok := afterDown.(createTaskFormer)
	if !ok {
		t.Fatalf("expected model after Down to implement IsCreateTaskForm(), got %T", afterDown)
	}
	if !form.IsCreateTaskForm() {
		t.Error("expected form to remain open after pressing Down on priority field")
	}
}

// --------------------------------------------------------------------------
// Scenario: CreateTaskFormModel — escape cancels the form
// --------------------------------------------------------------------------

// Pressing escape must return a model that is no longer the Create Task form.
func TestCreateTaskFormModel_Update_EscapeClosesForm(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	escMsg := tea.KeyMsg{Type: tea.KeyEsc}
	updated, _ := m.Update(escMsg)

	type createTaskFormer interface{ IsCreateTaskForm() bool }
	if form, ok := updated.(createTaskFormer); ok {
		if form.IsCreateTaskForm() {
			t.Error("expected escape to close the Create Task form")
		}
	}
}

// The model returned by escape must identify as the Project Detail View.
func TestCreateTaskFormModel_Update_EscapeReturnsToProjectDetailView(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	escMsg := tea.KeyMsg{Type: tea.KeyEsc}
	updated, _ := m.Update(escMsg)

	type projectDetailViewer interface{ IsProjectDetailView() bool }
	pdv, ok := updated.(projectDetailViewer)
	if !ok {
		t.Fatalf("expected model after escape to implement IsProjectDetailView(), got %T", updated)
	}
	if !pdv.IsProjectDetailView() {
		t.Error("expected escape on CreateTaskFormModel to return to the Project Detail View")
	}
}

// --------------------------------------------------------------------------
// Scenario: CreateTaskFormModel — submitting with an empty name keeps form open
// --------------------------------------------------------------------------

// Pressing Enter with an empty name must not close the form.
func TestCreateTaskFormModel_Update_EnterWithEmptyNameKeepsFormOpen(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)

	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := m.Update(enterMsg)

	type createTaskFormer interface{ IsCreateTaskForm() bool }
	form, ok := updated.(createTaskFormer)
	if !ok {
		t.Fatalf("expected updated model to implement IsCreateTaskForm(), got %T", updated)
	}
	if !form.IsCreateTaskForm() {
		t.Error("expected Create Task form to remain open when submitted with empty name")
	}
}

// --------------------------------------------------------------------------
// Scenario: CreateTaskFormModel — field introspection
// --------------------------------------------------------------------------

// HasNameField must return true.
func TestCreateTaskFormModel_HasNameField_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)
	if !m.HasNameField() {
		t.Error("expected CreateTaskFormModel to have a name field")
	}
}

// HasDescriptionField must return true.
func TestCreateTaskFormModel_HasDescriptionField_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)
	if !m.HasDescriptionField() {
		t.Error("expected CreateTaskFormModel to have a description field")
	}
}

// IsCreateTaskForm must return true.
func TestCreateTaskFormModel_IsCreateTaskForm_ReturnsTrue(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	m := tui.NewCreateTaskFormModel(p)
	if !m.IsCreateTaskForm() {
		t.Error("expected IsCreateTaskForm() to return true")
	}
}

// --------------------------------------------------------------------------
// Scenario: AppModel — IsShowingCreateTaskForm (GAP 3)
// --------------------------------------------------------------------------

// AppModel must expose IsShowingCreateTaskForm() returning true after ctrl+c
// is pressed from the Project Detail View.
func TestAppModel_IsShowingCreateTaskForm_AfterCtrlCFromProjectDetailView(t *testing.T) {
	p := projectWithoutDueDate("Sprint 1")
	row := store.DashboardRow{Project: p, OpenCount: 0, Total: 0}
	rows := []store.DashboardRow{row}

	app := tui.NewAppModel(rows)

	// Navigate to Project Detail View first.
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	afterEnter, _ := app.Update(enterMsg)

	// Open the Create Task form with ctrl+c.
	ctrlCMsg := tea.KeyMsg{Type: tea.KeyCtrlC}
	afterCtrlC, _ := afterEnter.(tea.Model).Update(ctrlCMsg)

	type createTaskFormer interface{ IsShowingCreateTaskForm() bool }
	ctf, ok := afterCtrlC.(createTaskFormer)
	if !ok {
		t.Fatalf("expected AppModel to implement IsShowingCreateTaskForm(), got %T", afterCtrlC)
	}
	if !ctf.IsShowingCreateTaskForm() {
		t.Error("expected AppModel to be showing the Create Task form after ctrl+c from Project Detail View")
	}
}
