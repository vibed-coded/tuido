package acceptance_test

// Acceptance tests for Feature: Historical Dashboard
// Gherkin source: features/historical-dashboard.feature
//
// Scenarios are exercised as a full vertical slice:
//   ProjectStore.ListClosedWithTaskCounts (SQLite persistence)
//   → store.DashboardRow read model
//   → tui.HistoricalDashboardModel (Bubble Tea rendering)
//   → tui.AppModel (navigation via tea.Cmd)
//
// Each scenario receives a fresh world via newHistoricalDashboardWorld(t).
// Navigation is exercised through tui.AppModel, which owns the active screen
// and handles navigation commands emitted by DashboardModel and
// HistoricalDashboardModel.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
	"github.com/vibed-coded/tuido/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

// --------------------------------------------------------------------------
// Test world
// --------------------------------------------------------------------------

type historicalDashboardWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore

	// rows returned by ListClosedWithTaskCounts during the "When" step
	rows []store.DashboardRow

	// the AppModel used for navigation scenarios
	app *tui.AppModel

	// the HistoricalDashboardModel used for rendering-only scenarios
	histModel *tui.HistoricalDashboardModel

	// seeded projects by label
	projects map[string]*domain.Project

	// the single project under test
	currentProject *domain.Project
}

func newHistoricalDashboardWorld(t *testing.T) *historicalDashboardWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &historicalDashboardWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
		projects:     make(map[string]*domain.Project),
	}
}

// --------------------------------------------------------------------------
// Background step
// --------------------------------------------------------------------------

// Background: Given the application is running
func (w *historicalDashboardWorld) theApplicationIsRunning(ctx context.Context) error {
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("seed AppModel (open rows): %w", err)
	}
	app := tui.NewAppModel(rows)
	w.app = &app
	return nil
}

// --------------------------------------------------------------------------
// Given steps — navigation scenarios
// --------------------------------------------------------------------------

// Given the Active Dashboard is displayed
func (w *historicalDashboardWorld) theActiveDashboardIsDisplayedHist(ctx context.Context) error {
	// Ensure AppModel is initialised and showing the Active Dashboard.
	if w.app == nil {
		return w.theApplicationIsRunning(ctx)
	}
	if !w.app.IsShowingActiveDashboard() {
		return fmt.Errorf("expected AppModel to be on the Active Dashboard")
	}
	return nil
}

// Given the Historical Dashboard is displayed
func (w *historicalDashboardWorld) theHistoricalDashboardIsDisplayedGiven(ctx context.Context) error {
	if err := w.theApplicationIsRunning(ctx); err != nil {
		return err
	}
	// Navigate to the Historical Dashboard by pressing ctrl+h.
	hMsg := tea.KeyMsg{Type: tea.KeyCtrlH}
	updated, _ := w.app.Update(hMsg)
	if app, ok := updated.(tui.AppModel); ok {
		w.app = &app
	}
	if !w.app.IsShowingHistoricalDashboard() {
		return fmt.Errorf("expected AppModel to be on the Historical Dashboard after pressing H")
	}
	// Also initialise histModel so Then steps can inspect it.
	return w.theHistoricalDashboardIsDisplayedWhen(ctx)
}

// --------------------------------------------------------------------------
// Given steps — data seeding
// --------------------------------------------------------------------------

// Given a Closed Project named {string}
func (w *historicalDashboardWorld) aClosedProjectNamed(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return fmt.Errorf("seed Closed Project %q: %w", name, err)
	}
	if err := w.projectStore.SetState(p.ID, domain.StateClosed); err != nil {
		return fmt.Errorf("close Project %q: %w", name, err)
	}
	p.State = domain.StateClosed
	w.projects[name] = p
	w.currentProject = p
	return nil
}

// Given an Open Project named {string}
func (w *historicalDashboardWorld) anOpenProjectNamed(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return fmt.Errorf("seed Open Project %q: %w", name, err)
	}
	w.projects[name] = p
	return nil
}

// Given a Closed Project named {string} with a due date of {string}
func (w *historicalDashboardWorld) aClosedProjectNamedWithADueDateOf(ctx context.Context, name, dateStr string) error {
	due, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("parse due date %q: %w", dateStr, err)
	}
	p, err := w.projectStore.Create(name, "", &due)
	if err != nil {
		return fmt.Errorf("seed Closed Project %q: %w", name, err)
	}
	if err := w.projectStore.SetState(p.ID, domain.StateClosed); err != nil {
		return fmt.Errorf("close Project %q: %w", name, err)
	}
	p.State = domain.StateClosed
	p.DueDate = &due
	w.projects[name] = p
	w.currentProject = p
	return nil
}

// Given the Project has {int} Open Tasks and {int} Done Tasks
func (w *historicalDashboardWorld) theProjectHasOpenTasksAndDoneTasks(ctx context.Context, openCount, doneCount int) error {
	if w.currentProject == nil {
		return fmt.Errorf("no current Project in world")
	}
	for i := 0; i < openCount; i++ {
		if _, err := w.projectStore.CreateTask(w.currentProject.ID, fmt.Sprintf("open task %d", i+1), domain.StateOpen); err != nil {
			return fmt.Errorf("CreateTask(Open): %w", err)
		}
	}
	for i := 0; i < doneCount; i++ {
		if _, err := w.projectStore.CreateTask(w.currentProject.ID, fmt.Sprintf("done task %d", i+1), domain.StateDone); err != nil {
			return fmt.Errorf("CreateTask(Done): %w", err)
		}
	}
	return nil
}

// Given a Closed Project named {string} with no due date
func (w *historicalDashboardWorld) aClosedProjectNamedWithNoDueDate(ctx context.Context, name string) error {
	return w.aClosedProjectNamed(ctx, name)
}

// Given the Project has {int} Open Task, {int} Done Tasks, and {int} Closed Tasks
func (w *historicalDashboardWorld) theProjectHasOpenTaskDoneTasksAndClosedTasks(ctx context.Context, openCount, doneCount, closedCount int) error {
	if w.currentProject == nil {
		return fmt.Errorf("no current Project in world")
	}
	for i := 0; i < openCount; i++ {
		if _, err := w.projectStore.CreateTask(w.currentProject.ID, fmt.Sprintf("open task %d", i+1), domain.StateOpen); err != nil {
			return fmt.Errorf("CreateTask(Open): %w", err)
		}
	}
	for i := 0; i < doneCount; i++ {
		if _, err := w.projectStore.CreateTask(w.currentProject.ID, fmt.Sprintf("done task %d", i+1), domain.StateDone); err != nil {
			return fmt.Errorf("CreateTask(Done): %w", err)
		}
	}
	for i := 0; i < closedCount; i++ {
		if _, err := w.projectStore.CreateTask(w.currentProject.ID, fmt.Sprintf("closed task %d", i+1), domain.StateClosed); err != nil {
			return fmt.Errorf("CreateTask(Closed): %w", err)
		}
	}
	return nil
}

// Given a Closed Project named {string} with no Tasks
func (w *historicalDashboardWorld) aClosedProjectNamedWithNoTasks(ctx context.Context, name string) error {
	return w.aClosedProjectNamed(ctx, name)
}

// Given no Closed Projects exist
func (w *historicalDashboardWorld) noClosedProjectsExist(ctx context.Context) error {
	// In-memory DB is empty by construction; guard that no closed projects leaked.
	rows, err := w.projectStore.ListClosedWithTaskCounts()
	if err != nil {
		return err
	}
	if len(rows) != 0 {
		return fmt.Errorf("expected no Closed Projects to exist, got %d", len(rows))
	}
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// When the user presses {string}
func (w *historicalDashboardWorld) theUserPresses(ctx context.Context, key string) error {
	if w.app == nil {
		return fmt.Errorf("AppModel not initialised before key press")
	}
	var msg tea.KeyMsg
	switch key {
	case "ctrl+h":
		msg = tea.KeyMsg{Type: tea.KeyCtrlH}
	case "ctrl+a":
		msg = tea.KeyMsg{Type: tea.KeyCtrlA}
	default:
		return fmt.Errorf("unrecognised key %q in step", key)
	}
	updated, _ := w.app.Update(msg)
	if app, ok := updated.(tui.AppModel); ok {
		w.app = &app
	}
	return nil
}

// When the Historical Dashboard is displayed (When step — queries store)
func (w *historicalDashboardWorld) theHistoricalDashboardIsDisplayedWhen(ctx context.Context) error {
	rows, err := w.projectStore.ListClosedWithTaskCounts()
	if err != nil {
		return fmt.Errorf("ListClosedWithTaskCounts: %w", err)
	}
	w.rows = rows
	m := tui.NewHistoricalDashboardModel(rows)
	w.histModel = &m
	return nil
}

// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Then the Historical Dashboard is displayed
func (w *historicalDashboardWorld) theHistoricalDashboardIsDisplayedThen(ctx context.Context) error {
	if w.app == nil {
		return fmt.Errorf("AppModel is nil")
	}
	if !w.app.IsShowingHistoricalDashboard() {
		return fmt.Errorf("expected AppModel to be showing the Historical Dashboard")
	}
	return nil
}

// Then the Active Dashboard is displayed
func (w *historicalDashboardWorld) theActiveDashboardIsDisplayedThen(ctx context.Context) error {
	if w.app == nil {
		return fmt.Errorf("AppModel is nil")
	}
	if !w.app.IsShowingActiveDashboard() {
		return fmt.Errorf("expected AppModel to be showing the Active Dashboard")
	}
	return nil
}

// Then {string} appears in the project list
func (w *historicalDashboardWorld) appearsInTheProjectList(ctx context.Context, name string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	if !strings.Contains(view, name) {
		return fmt.Errorf("expected %q to appear in View(), got:\n%s", name, view)
	}
	return nil
}

// Then {string} does not appear in the project list
func (w *historicalDashboardWorld) doesNotAppearInTheProjectList(ctx context.Context, name string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	if strings.Contains(view, name) {
		return fmt.Errorf("expected %q NOT to appear in View(), but it did:\n%s", name, view)
	}
	return nil
}

// Then the row for {string} shows the task count {string}
func (w *historicalDashboardWorld) theRowForShowsTheTaskCount(ctx context.Context, name, count string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	if !strings.Contains(view, count) {
		return fmt.Errorf("expected task count %q in View() for project %q, got:\n%s", count, name, view)
	}
	return nil
}

// Then the row for {string} shows the due date {string}
func (w *historicalDashboardWorld) theRowForShowsTheDueDate(ctx context.Context, name, dateStr string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	if !strings.Contains(view, dateStr) {
		return fmt.Errorf("expected due date %q in View() for project %q, got:\n%s", dateStr, name, view)
	}
	return nil
}

// Then the row for {string} shows no due date
func (w *historicalDashboardWorld) theRowForShowsNoDueDate(ctx context.Context, name string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	// Find the row for the named project and confirm DueDateStr is empty.
	for _, row := range w.rows {
		if row.Project.Name == name {
			if row.DueDateStr != "" {
				return fmt.Errorf("expected no due date for %q, got %q", name, row.DueDateStr)
			}
			return nil
		}
	}
	return fmt.Errorf("no row found for project %q in rows", name)
}

// Then the project list order is {string}, {string}, {string}
func (w *historicalDashboardWorld) theProjectListOrderIs(ctx context.Context, first, second, third string) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	pos := func(name string) int { return strings.Index(view, name) }
	p1, p2, p3 := pos(first), pos(second), pos(third)
	if p1 < 0 || p2 < 0 || p3 < 0 {
		return fmt.Errorf("one or more project names not found in View(); first=%d second=%d third=%d\n%s", p1, p2, p3, view)
	}
	if !(p1 < p2 && p2 < p3) {
		return fmt.Errorf("expected order %q < %q < %q in View(), got positions %d, %d, %d", first, second, third, p1, p2, p3)
	}
	return nil
}

// Then an empty-state message is shown
func (w *historicalDashboardWorld) anEmptyStateMessageIsShown(ctx context.Context) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	view := w.histModel.View()
	if strings.TrimSpace(view) == "" {
		return fmt.Errorf("expected an empty-state message, got blank output")
	}
	// The message must not be a project row — no project names are seeded.
	return nil
}

// Then no actions are available for the Project
func (w *historicalDashboardWorld) noActionsAreAvailableForTheProject(ctx context.Context) error {
	if w.histModel == nil {
		return fmt.Errorf("HistoricalDashboardModel not initialised")
	}
	if !w.histModel.IsReadOnly() {
		return fmt.Errorf("expected HistoricalDashboardModel to be read-only")
	}
	return nil
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeHistoricalDashboardScenario(w *historicalDashboardWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Background
		sc.Step(`^the application is running$`, w.theApplicationIsRunning)

		// Given
		sc.Given(`^the Active Dashboard is displayed$`, w.theActiveDashboardIsDisplayedHist)
		sc.Given(`^the Historical Dashboard is displayed$`, w.theHistoricalDashboardIsDisplayedGiven)
		sc.Step(`^a Closed Project named "([^"]*)"$`, w.aClosedProjectNamed)
		sc.Step(`^an Open Project named "([^"]*)"$`, w.anOpenProjectNamed)
		sc.Step(`^a Closed Project named "([^"]*)" with a due date of "([^"]*)"$`, w.aClosedProjectNamedWithADueDateOf)
		sc.Step(`^the Project has (\d+) Open Tasks and (\d+) Done Tasks$`, w.theProjectHasOpenTasksAndDoneTasks)
		sc.Step(`^a Closed Project named "([^"]*)" with no due date$`, w.aClosedProjectNamedWithNoDueDate)
		sc.Step(`^the Project has (\d+) Open Task, (\d+) Done Tasks, and (\d+) Closed Tasks$`, w.theProjectHasOpenTaskDoneTasksAndClosedTasks)
		sc.Step(`^a Closed Project named "([^"]*)" with no Tasks$`, w.aClosedProjectNamedWithNoTasks)
		sc.Step(`^no Closed Projects exist$`, w.noClosedProjectsExist)

		// When
		sc.Step(`^the user presses "([^"]*)"$`, w.theUserPresses)
		sc.When(`^the Historical Dashboard is displayed$`, w.theHistoricalDashboardIsDisplayedWhen)

		// Then
		sc.Then(`^the Historical Dashboard is displayed$`, w.theHistoricalDashboardIsDisplayedThen)
		sc.Then(`^the Active Dashboard is displayed$`, w.theActiveDashboardIsDisplayedThen)
		sc.Step(`^"([^"]*)" appears in the project list$`, w.appearsInTheProjectList)
		sc.Step(`^"([^"]*)" does not appear in the project list$`, w.doesNotAppearInTheProjectList)
		sc.Step(`^the row for "([^"]*)" shows the task count "([^"]*)"$`, w.theRowForShowsTheTaskCount)
		sc.Step(`^the row for "([^"]*)" shows the due date "([^"]*)"$`, w.theRowForShowsTheDueDate)
		sc.Step(`^the row for "([^"]*)" shows no due date$`, w.theRowForShowsNoDueDate)
		sc.Step(`^the project list order is "([^"]*)", "([^"]*)", "([^"]*)"$`, w.theProjectListOrderIs)
		sc.Step(`^an empty-state message is shown$`, w.anEmptyStateMessageIsShown)
		sc.Step(`^no actions are available for the Project$`, w.noActionsAreAvailableForTheProject)
	}
}

func TestHistoricalDashboard(t *testing.T) {
	suite := godog.TestSuite{
		Name: "historical-dashboard",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newHistoricalDashboardWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeHistoricalDashboardScenario(w)(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../features/historical-dashboard.feature"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
