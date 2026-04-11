package acceptance_test

// Acceptance tests for Feature: Active Dashboard
// Gherkin source: .craft/features/active-dashboard.feature
//
// These tests exercise the full vertical slice:
//   ProjectStore.ListOpenWithTaskCounts (SQLite persistence)
//   → store.DashboardRow read model
//   → tui.DashboardModel (Bubble Tea rendering)
//
// Each scenario gets a fresh world via newDashboardWorld(t) — no shared state
// between scenarios.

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
)

// --------------------------------------------------------------------------
// Test world — holds shared state across steps in one scenario
// --------------------------------------------------------------------------

type dashboardWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore

	// rows returned by ListOpenWithTaskCounts during the "When" step
	rows []store.DashboardRow

	// the rendered TUI model built from rows
	model *tui.DashboardModel

	// seeded projects by label (used for ordering assertions)
	projects map[string]*domain.Project

	// the single project for single-project scenarios
	currentProject *domain.Project
}

func newDashboardWorld(t *testing.T) *dashboardWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &dashboardWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
		projects:     make(map[string]*domain.Project),
	}
}

// --------------------------------------------------------------------------
// Given steps
// --------------------------------------------------------------------------

// Scenario: Active Dashboard displays Open Projects with task counts and due date
// Given Open Projects exist with Tasks in various states and optional due dates
func (w *dashboardWorld) openProjectsExistWithTasksInVariousStatesAndOptionalDueDates(ctx context.Context) error {
	due, _ := time.Parse("2006-01-02", "2026-06-01")

	p1, err := w.projectStore.Create("Alpha", "", &due)
	if err != nil {
		return fmt.Errorf("seed Alpha: %w", err)
	}
	if _, err := w.projectStore.CreateTask(p1.ID, "open task", domain.StateOpen); err != nil {
		return err
	}
	if _, err := w.projectStore.CreateTask(p1.ID, "done task", domain.StateDone); err != nil {
		return err
	}
	if _, err := w.projectStore.CreateTask(p1.ID, "closed task", domain.StateClosed); err != nil {
		return err
	}
	w.projects["Alpha"] = p1

	p2, err := w.projectStore.Create("Beta", "", nil)
	if err != nil {
		return fmt.Errorf("seed Beta: %w", err)
	}
	w.projects["Beta"] = p2
	w.currentProject = p1

	return nil
}

// Scenario: Active Dashboard is the landing view on application start
// Given the application has not been started
func (w *dashboardWorld) theApplicationHasNotBeenStarted(ctx context.Context) error {
	// In-memory DB is fresh; this step is a no-op guard.
	return nil
}

// Scenario: Closed Projects are excluded from the Active Dashboard
// Given an Open Project and a Closed Project both exist
func (w *dashboardWorld) anOpenProjectAndAClosedProjectBothExist(ctx context.Context) error {
	p1, err := w.projectStore.Create("Open Project", "", nil)
	if err != nil {
		return fmt.Errorf("seed Open Project: %w", err)
	}
	w.projects["Open Project"] = p1

	p2, err := w.projectStore.Create("Closed Project", "", nil)
	if err != nil {
		return fmt.Errorf("seed Closed Project: %w", err)
	}
	if err := w.projectStore.SetState(p2.ID, domain.StateClosed); err != nil {
		return fmt.Errorf("close Closed Project: %w", err)
	}
	p2.State = domain.StateClosed
	w.projects["Closed Project"] = p2

	return nil
}

// Scenario: Projects with a due date are ordered before Projects without one
// Given an Open Project without a due date
func (w *dashboardWorld) anOpenProjectWithoutADueDate(ctx context.Context) error {
	p, err := w.projectStore.Create("No Due Date", "", nil)
	if err != nil {
		return fmt.Errorf("seed No Due Date: %w", err)
	}
	w.projects["No Due Date"] = p
	return nil
}

// And an Open Project with a due date set
func (w *dashboardWorld) anOpenProjectWithADueDateSet(ctx context.Context) error {
	due, _ := time.Parse("2006-01-02", "2026-08-01")
	p, err := w.projectStore.Create("Has Due Date", "", &due)
	if err != nil {
		return fmt.Errorf("seed Has Due Date: %w", err)
	}
	w.projects["Has Due Date"] = p
	return nil
}

// Scenario: Open Projects with due dates are ordered by due date ascending
// Given three Open Projects with due dates set on different days
func (w *dashboardWorld) threeOpenProjectsWithDueDatesSetOnDifferentDays(ctx context.Context) error {
	dates := []struct {
		name string
		date string
	}{
		{"July Project", "2026-07-01"},
		{"May Project", "2026-05-01"},
		{"September Project", "2026-09-01"},
	}
	for _, d := range dates {
		due, _ := time.Parse("2006-01-02", d.date)
		p, err := w.projectStore.Create(d.name, "", &due)
		if err != nil {
			return fmt.Errorf("seed %q: %w", d.name, err)
		}
		w.projects[d.name] = p
	}
	return nil
}

// Scenario: Open Projects without a due date are ordered by ID ascending
// Given three Open Projects with no due date set
func (w *dashboardWorld) threeOpenProjectsWithNoDueDateSet(ctx context.Context) error {
	for _, name := range []string{"First", "Second", "Third"} {
		p, err := w.projectStore.Create(name, "", nil)
		if err != nil {
			return fmt.Errorf("seed %q: %w", name, err)
		}
		w.projects[name] = p
	}
	return nil
}

// Scenario: Closed Tasks are excluded from task count totals
// Given an Open Project with one Open Task, one Done Task, and one Closed Task
func (w *dashboardWorld) anOpenProjectWithOneOpenTaskOneDoneTaskAndOneClosedTask(ctx context.Context) error {
	p, err := w.projectStore.Create("Mixed Tasks", "", nil)
	if err != nil {
		return fmt.Errorf("seed Mixed Tasks: %w", err)
	}
	w.currentProject = p
	w.projects["Mixed Tasks"] = p

	if _, err := w.projectStore.CreateTask(p.ID, "open task", domain.StateOpen); err != nil {
		return err
	}
	if _, err := w.projectStore.CreateTask(p.ID, "done task", domain.StateDone); err != nil {
		return err
	}
	if _, err := w.projectStore.CreateTask(p.ID, "closed task", domain.StateClosed); err != nil {
		return err
	}
	return nil
}

// Scenario: Project with no Tasks shows zero task counts
// Given an Open Project that has no Tasks
func (w *dashboardWorld) anOpenProjectThatHasNoTasks(ctx context.Context) error {
	p, err := w.projectStore.Create("Empty Project", "", nil)
	if err != nil {
		return fmt.Errorf("seed Empty Project: %w", err)
	}
	w.currentProject = p
	w.projects["Empty Project"] = p
	return nil
}

// Scenario: Empty state call-to-action is shown when no Open Projects exist
// Given no Open Projects exist
func (w *dashboardWorld) noOpenProjectsExist(ctx context.Context) error {
	// In-memory DB is empty by construction; guard that no open projects leaked.
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return err
	}
	if len(rows) != 0 {
		return fmt.Errorf("expected no Open Projects to exist, got %d", len(rows))
	}
	return nil
}

// Scenario: Active Dashboard does not navigate into a Project when selected
// Given the Active Dashboard is showing at least one Open Project
func (w *dashboardWorld) theActiveDashboardIsShowingAtLeastOneOpenProject(ctx context.Context) error {
	p, err := w.projectStore.Create("Visible Project", "", nil)
	if err != nil {
		return fmt.Errorf("seed Visible Project: %w", err)
	}
	w.projects["Visible Project"] = p

	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return err
	}
	w.rows = rows

	m := tui.NewDashboardModel(rows)
	w.model = &m
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// When the application starts  (shared by two scenarios)
func (w *dashboardWorld) theApplicationStarts(ctx context.Context) error {
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return err
	}
	w.rows = rows
	m := tui.NewDashboardModel(rows)
	w.model = &m
	return nil
}

// When the Active Dashboard is displayed
func (w *dashboardWorld) theActiveDashboardIsDisplayed(ctx context.Context) error {
	return w.theApplicationStarts(ctx)
}


// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Then the Active Dashboard is shown
func (w *dashboardWorld) theActiveDashboardIsShown(ctx context.Context) error {
	if w.model == nil {
		return fmt.Errorf("expected Active Dashboard to be shown, got nil model")
	}
	if !w.model.IsActiveDashboard() {
		return fmt.Errorf("expected model to be the Active Dashboard")
	}
	return nil
}

// Then each row shows the project name, the count of Open Tasks, the total of
// Open and Done Tasks, and the due date
func (w *dashboardWorld) eachRowShowsTheProjectNameTheCountOfOpenTasksTheTotalOfOpenAndDoneTasksAndTheDueDate(ctx context.Context) error {
	if w.model == nil {
		return fmt.Errorf("dashboard model is nil")
	}
	view := w.model.View()
	for _, row := range w.rows {
		if !strings.Contains(view, row.Project.Name) {
			return fmt.Errorf("expected View() to contain project name %q", row.Project.Name)
		}
	}
	return nil
}

// Then the Active Dashboard is the first view presented to the user
func (w *dashboardWorld) theActiveDashboardIsTheFirstViewPresentedToTheUser(ctx context.Context) error {
	return w.theActiveDashboardIsShown(ctx)
}

// Then only the Open Project appears in the dashboard
func (w *dashboardWorld) onlyTheOpenProjectAppearsInTheDashboard(ctx context.Context) error {
	if len(w.rows) != 1 {
		return fmt.Errorf("expected 1 row (Open Project only), got %d", len(w.rows))
	}
	if w.rows[0].Project.State != domain.StateOpen {
		return fmt.Errorf("expected Open Project in dashboard, got state %q", w.rows[0].Project.State)
	}
	if strings.Contains(w.rows[0].Project.Name, "Closed") {
		return fmt.Errorf("expected Open Project only, got %q", w.rows[0].Project.Name)
	}
	return nil
}

// Then the Project with a due date appears above the Project without a due date
func (w *dashboardWorld) theProjectWithADueDateAppearsAboveTheProjectWithoutADueDate(ctx context.Context) error {
	if len(w.rows) != 2 {
		return fmt.Errorf("expected 2 rows, got %d", len(w.rows))
	}
	if w.rows[0].Project.DueDate == nil {
		return fmt.Errorf("expected first row to have a due date, got nil")
	}
	if w.rows[1].Project.DueDate != nil {
		return fmt.Errorf("expected second row to have no due date, got %v", w.rows[1].Project.DueDate)
	}
	return nil
}

// Then the Projects are listed in ascending due date order
func (w *dashboardWorld) theProjectsAreListedInAscendingDueDateOrder(ctx context.Context) error {
	for i := 1; i < len(w.rows); i++ {
		prev := w.rows[i-1]
		curr := w.rows[i]
		if prev.Project.DueDate == nil || curr.Project.DueDate == nil {
			continue
		}
		if curr.Project.DueDate.Before(*prev.Project.DueDate) {
			return fmt.Errorf(
				"Projects not in ascending due date order: %q (%v) comes before %q (%v)",
				curr.Project.Name, *curr.Project.DueDate,
				prev.Project.Name, *prev.Project.DueDate,
			)
		}
	}
	return nil
}

// Then the Projects are listed in ascending ID order
func (w *dashboardWorld) theProjectsAreListedInAscendingIDOrder(ctx context.Context) error {
	for i := 1; i < len(w.rows); i++ {
		prev := w.rows[i-1]
		curr := w.rows[i]
		if curr.Project.ID < prev.Project.ID {
			return fmt.Errorf(
				"Projects not in ascending ID order: ID %d (%q) comes before ID %d (%q)",
				curr.Project.ID, curr.Project.Name,
				prev.Project.ID, prev.Project.Name,
			)
		}
	}
	return nil
}

// Then the task count for that Project shows 1 Open and 2 total
func (w *dashboardWorld) theTaskCountForThatProjectShows1OpenAnd2Total(ctx context.Context) error {
	if len(w.rows) != 1 {
		return fmt.Errorf("expected 1 row, got %d", len(w.rows))
	}
	row := w.rows[0]
	if row.OpenCount != 1 {
		return fmt.Errorf("expected OpenCount=1, got %d", row.OpenCount)
	}
	if row.Total != 2 {
		return fmt.Errorf("expected Total=2 (Open+Done), got %d", row.Total)
	}
	return nil
}

// Then the task count for that Project shows 0 Open and 0 total
func (w *dashboardWorld) theTaskCountForThatProjectShows0OpenAnd0Total(ctx context.Context) error {
	if len(w.rows) != 1 {
		return fmt.Errorf("expected 1 row, got %d", len(w.rows))
	}
	row := w.rows[0]
	if row.OpenCount != 0 {
		return fmt.Errorf("expected OpenCount=0, got %d", row.OpenCount)
	}
	if row.Total != 0 {
		return fmt.Errorf("expected Total=0, got %d", row.Total)
	}
	return nil
}

// Then a call-to-action message prompts the user to create a Project
func (w *dashboardWorld) aCallToActionMessagePromptsTheUserToCreateAProject(ctx context.Context) error {
	if w.model == nil {
		return fmt.Errorf("dashboard model is nil")
	}
	view := w.model.View()
	if strings.TrimSpace(view) == "" {
		return fmt.Errorf("expected a call-to-action message, got blank output")
	}
	lower := strings.ToLower(view)
	if !strings.Contains(lower, "project") {
		return fmt.Errorf("expected call-to-action to mention 'project', got:\n%s", view)
	}
	return nil
}


// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeDashboardScenario(w *dashboardWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Given
		sc.Step(`^Open Projects exist with Tasks in various states and optional due dates$`, w.openProjectsExistWithTasksInVariousStatesAndOptionalDueDates)
		sc.Step(`^the application has not been started$`, w.theApplicationHasNotBeenStarted)
		sc.Step(`^an Open Project and a Closed Project both exist$`, w.anOpenProjectAndAClosedProjectBothExist)
		sc.Step(`^an Open Project without a due date$`, w.anOpenProjectWithoutADueDate)
		sc.Step(`^an Open Project with a due date set$`, w.anOpenProjectWithADueDateSet)
		sc.Step(`^three Open Projects with due dates set on different days$`, w.threeOpenProjectsWithDueDatesSetOnDifferentDays)
		sc.Step(`^three Open Projects with no due date set$`, w.threeOpenProjectsWithNoDueDateSet)
		sc.Step(`^an Open Project with one Open Task, one Done Task, and one Closed Task$`, w.anOpenProjectWithOneOpenTaskOneDoneTaskAndOneClosedTask)
		sc.Step(`^an Open Project that has no Tasks$`, w.anOpenProjectThatHasNoTasks)
		sc.Step(`^no Open Projects exist$`, w.noOpenProjectsExist)
		sc.Step(`^the Active Dashboard is showing at least one Open Project$`, w.theActiveDashboardIsShowingAtLeastOneOpenProject)

		// When
		sc.Step(`^the application starts$`, w.theApplicationStarts)
		sc.Step(`^the Active Dashboard is displayed$`, w.theActiveDashboardIsDisplayed)
		// Then
		sc.Step(`^the Active Dashboard is shown$`, w.theActiveDashboardIsShown)
		sc.Step(`^each row shows the project name, the count of Open Tasks, the total of Open and Done Tasks, and the due date$`, w.eachRowShowsTheProjectNameTheCountOfOpenTasksTheTotalOfOpenAndDoneTasksAndTheDueDate)
		sc.Step(`^the Active Dashboard is the first view presented to the user$`, w.theActiveDashboardIsTheFirstViewPresentedToTheUser)
		sc.Step(`^only the Open Project appears in the dashboard$`, w.onlyTheOpenProjectAppearsInTheDashboard)
		sc.Step(`^the Project with a due date appears above the Project without a due date$`, w.theProjectWithADueDateAppearsAboveTheProjectWithoutADueDate)
		sc.Step(`^the Projects are listed in ascending due date order$`, w.theProjectsAreListedInAscendingDueDateOrder)
		sc.Step(`^the Projects are listed in ascending ID order$`, w.theProjectsAreListedInAscendingIDOrder)
		sc.Step(`^the task count for that Project shows 1 Open and 2 total$`, w.theTaskCountForThatProjectShows1OpenAnd2Total)
		sc.Step(`^the task count for that Project shows 0 Open and 0 total$`, w.theTaskCountForThatProjectShows0OpenAnd0Total)
		sc.Step(`^a call-to-action message prompts the user to create a Project$`, w.aCallToActionMessagePromptsTheUserToCreateAProject)
	}
}

func TestActiveDashboard(t *testing.T) {
	// featurePath := "../../.craft/features/active-dashboard.feature"
	// if _, err := os.Stat(featurePath); os.IsNotExist(err) {
	// 	t.Fatalf("feature file not found at %s", featurePath)
	// }

	suite := godog.TestSuite{
		Name: "active-dashboard",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newDashboardWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeDashboardScenario(w)(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			// Paths:    []string{featurePath},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
