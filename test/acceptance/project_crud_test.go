package acceptance_test

// Acceptance tests for Feature: Project CRUD
// Gherkin source: .craft/features/project-crud.feature
//
// These tests exercise the full vertical slice:
// ProjectStore (SQLite persistence) → domain.Project model.
// No TUI layer is exercised here; the TUI is driven by the same
// ProjectStore methods tested below.

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/cucumber/godog"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// --------------------------------------------------------------------------
// Test world — holds shared state across steps in one scenario
// --------------------------------------------------------------------------

type projectWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore

	// last project operated on in the current scenario
	currentProject *domain.Project

	// projects seeded for list/view scenarios
	seededProjects []*domain.Project

	// tasks seeded alongside a project
	openTask *domain.Task
	doneTask *domain.Task

	// deletion confirmation state
	deleteConfirmed bool
	deleteCancelled bool
}

func newProjectWorld(t *testing.T) *projectWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}

	// Migrate schema — will panic until store.Migrate is implemented
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return &projectWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
	}
}

// --------------------------------------------------------------------------
// Step definitions
// --------------------------------------------------------------------------

func (w *projectWorld) noProjectsExist(ctx context.Context) error {
	// In-memory DB is empty by construction; this step is a no-op guard.
	projects, err := w.projectStore.List()
	if err != nil {
		return err
	}
	if len(projects) != 0 {
		return fmt.Errorf("expected no Projects to exist, got %d", len(projects))
	}
	return nil
}

func (w *projectWorld) theUserCreatesAProjectWithNameOnly(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return err
	}
	w.currentProject = p
	return nil
}

func (w *projectWorld) theUserCreatesAProjectWithNameAndDescription(ctx context.Context, name, description string) error {
	p, err := w.projectStore.Create(name, description, nil)
	if err != nil {
		return err
	}
	w.currentProject = p
	return nil
}

func (w *projectWorld) theUserCreatesAProjectWithNameAndDueDate(ctx context.Context, name, dueDateStr string) error {
	due, err := time.Parse("2006-01-02", dueDateStr)
	if err != nil {
		return fmt.Errorf("parse due date %q: %w", dueDateStr, err)
	}
	p, err := w.projectStore.Create(name, "", &due)
	if err != nil {
		return err
	}
	w.currentProject = p
	return nil
}

func (w *projectWorld) aProjectNamedExists(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return err
	}
	w.currentProject = p
	w.seededProjects = append(w.seededProjects, p)
	return nil
}

func (w *projectWorld) aProjectNamedExistsWithDescription(ctx context.Context, name, description string) error {
	p, err := w.projectStore.Create(name, description, nil)
	if err != nil {
		return err
	}
	w.currentProject = p
	w.seededProjects = append(w.seededProjects, p)
	return nil
}

func (w *projectWorld) anOpenProjectNamedExists(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return err
	}
	w.currentProject = p
	return nil
}

func (w *projectWorld) aClosedProjectNamedExists(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return err
	}
	if err := w.projectStore.SetState(p.ID, domain.StateClosed); err != nil {
		return err
	}
	p.State = domain.StateClosed
	w.currentProject = p
	return nil
}

func (w *projectWorld) theFollowingProjectsExist(ctx context.Context, table *godog.Table) error {
	// Skip header row
	for _, row := range table.Rows[1:] {
		name := row.Cells[0].Value
		stateStr := row.Cells[1].Value

		p, err := w.projectStore.Create(name, "", nil)
		if err != nil {
			return fmt.Errorf("seed project %q: %w", name, err)
		}
		if stateStr == string(domain.StateClosed) {
			if err := w.projectStore.SetState(p.ID, domain.StateClosed); err != nil {
				return fmt.Errorf("set state for %q: %w", name, err)
			}
			p.State = domain.StateClosed
		}
		w.seededProjects = append(w.seededProjects, p)
	}
	return nil
}

func (w *projectWorld) aProjectNamedExistsWithTwoTasks(ctx context.Context, name string) error {
	p, err := w.projectStore.Create(name, "", nil)
	if err != nil {
		return err
	}
	w.currentProject = p

	openTask, err := w.projectStore.CreateTask(p.ID, "open task", domain.StateOpen)
	if err != nil {
		return err
	}
	w.openTask = openTask

	doneTask, err := w.projectStore.CreateTask(p.ID, "done task", domain.StateDone)
	if err != nil {
		return err
	}
	w.doneTask = doneTask

	return nil
}

func (w *projectWorld) theProjectHasAnOpenTaskAndADoneTask(ctx context.Context) error {
	openTask, err := w.projectStore.CreateTask(w.currentProject.ID, "open task", domain.StateOpen)
	if err != nil {
		return err
	}
	w.openTask = openTask

	doneTask, err := w.projectStore.CreateTask(w.currentProject.ID, "done task", domain.StateDone)
	if err != nil {
		return err
	}
	w.doneTask = doneTask

	return nil
}

// --- When steps ---

func (w *projectWorld) theUserViewsTheProjectList(ctx context.Context) error {
	projects, err := w.projectStore.List()
	if err != nil {
		return err
	}
	w.seededProjects = projects
	return nil
}

func (w *projectWorld) theUserViewsTheDetailsOf(ctx context.Context, name string) error {
	projects, err := w.projectStore.List()
	if err != nil {
		return err
	}
	for _, p := range projects {
		if p.Name == name {
			w.currentProject = p
			return nil
		}
	}
	return fmt.Errorf("Project named %q not found", name)
}

func (w *projectWorld) theUserUpdatesTheProject(ctx context.Context, newName, newDescription, newDueDateStr string) error {
	due, err := time.Parse("2006-01-02", newDueDateStr)
	if err != nil {
		return fmt.Errorf("parse due date %q: %w", newDueDateStr, err)
	}
	updated, err := w.projectStore.Update(w.currentProject.ID, newName, newDescription, &due)
	if err != nil {
		return err
	}
	w.currentProject = updated
	return nil
}

func (w *projectWorld) theUserClosesTheProject(ctx context.Context) error {
	return w.projectStore.SetState(w.currentProject.ID, domain.StateClosed)
}

func (w *projectWorld) theUserReopensTheProject(ctx context.Context) error {
	return w.projectStore.SetState(w.currentProject.ID, domain.StateOpen)
}

func (w *projectWorld) theUserRequestsToDeleteTheProject(ctx context.Context) error {
	// Deletion is a two-step action: request then confirm/cancel.
	// The request step is a no-op here; confirm/cancel steps drive the actual call.
	return nil
}

func (w *projectWorld) theUserConfirmsTheDeletion(ctx context.Context) error {
	w.deleteConfirmed = true
	return w.projectStore.Delete(w.currentProject.ID)
}

func (w *projectWorld) theUserCancelsTheDeletion(ctx context.Context) error {
	w.deleteCancelled = true
	// No store call — cancellation means nothing happens.
	return nil
}

// --- Then steps ---

func (w *projectWorld) aProjectNamedExistsAssertion(ctx context.Context, name string) error {
	count, err := w.projectStore.CountByName(name)
	if err != nil {
		return err
	}
	if count < 1 {
		return fmt.Errorf("expected at least one Project named %q, got %d", name, count)
	}
	return nil
}

func (w *projectWorld) theProjectHasStateOpen(ctx context.Context) error {
	return w.assertCurrentProjectState(domain.StateOpen)
}

func (w *projectWorld) theProjectHasStateClosed(ctx context.Context) error {
	return w.assertCurrentProjectState(domain.StateClosed)
}

func (w *projectWorld) assertCurrentProjectState(want domain.State) error {
	fresh, err := w.projectStore.GetByID(w.currentProject.ID)
	if err != nil {
		return err
	}
	if fresh.State != want {
		return fmt.Errorf("expected Project state %q, got %q", want, fresh.State)
	}
	return nil
}

func (w *projectWorld) aProjectNamedExistsWithDescriptionAssertion(ctx context.Context, name, description string) error {
	count, err := w.projectStore.CountByName(name)
	if err != nil {
		return err
	}
	if count < 1 {
		return fmt.Errorf("expected a Project named %q to exist", name)
	}
	if w.currentProject.Description != description {
		return fmt.Errorf("expected description %q, got %q", description, w.currentProject.Description)
	}
	return nil
}

func (w *projectWorld) aProjectNamedExistsWithDueDateAssertion(ctx context.Context, name, dueDateStr string) error {
	want, err := time.Parse("2006-01-02", dueDateStr)
	if err != nil {
		return fmt.Errorf("parse due date %q: %w", dueDateStr, err)
	}
	if w.currentProject.DueDate == nil {
		return fmt.Errorf("expected due date %q, got nil", dueDateStr)
	}
	if !w.currentProject.DueDate.Equal(want) {
		return fmt.Errorf("expected due date %q, got %q", want, *w.currentProject.DueDate)
	}
	return nil
}

func (w *projectWorld) twoProjectsNamedExist(ctx context.Context, name string) error {
	count, err := w.projectStore.CountByName(name)
	if err != nil {
		return err
	}
	if count != 2 {
		return fmt.Errorf("expected 2 Projects named %q, got %d", name, count)
	}
	return nil
}

func (w *projectWorld) allThreeProjectsAreShown(ctx context.Context) error {
	if len(w.seededProjects) != 3 {
		return fmt.Errorf("expected 3 Projects, got %d", len(w.seededProjects))
	}
	return nil
}

func (w *projectWorld) theProjectNameIsShown(ctx context.Context, name string) error {
	if w.currentProject == nil {
		return fmt.Errorf("no current Project")
	}
	if w.currentProject.Name != name {
		return fmt.Errorf("expected name %q, got %q", name, w.currentProject.Name)
	}
	return nil
}

func (w *projectWorld) theDescriptionIsShown(ctx context.Context, description string) error {
	if w.currentProject == nil {
		return fmt.Errorf("no current Project")
	}
	if w.currentProject.Description != description {
		return fmt.Errorf("expected description %q, got %q", description, w.currentProject.Description)
	}
	return nil
}

func (w *projectWorld) theProjectHasName(ctx context.Context, name string) error {
	fresh, err := w.projectStore.GetByID(w.currentProject.ID)
	if err != nil {
		return err
	}
	if fresh.Name != name {
		return fmt.Errorf("expected name %q, got %q", name, fresh.Name)
	}
	return nil
}

func (w *projectWorld) theProjectHasDescription(ctx context.Context, description string) error {
	fresh, err := w.projectStore.GetByID(w.currentProject.ID)
	if err != nil {
		return err
	}
	if fresh.Description != description {
		return fmt.Errorf("expected description %q, got %q", description, fresh.Description)
	}
	return nil
}

func (w *projectWorld) theProjectHasDueDate(ctx context.Context, dueDateStr string) error {
	want, err := time.Parse("2006-01-02", dueDateStr)
	if err != nil {
		return fmt.Errorf("parse due date %q: %w", dueDateStr, err)
	}
	fresh, err := w.projectStore.GetByID(w.currentProject.ID)
	if err != nil {
		return err
	}
	if fresh.DueDate == nil {
		return fmt.Errorf("expected due date %q, got nil", dueDateStr)
	}
	if !fresh.DueDate.Equal(want) {
		return fmt.Errorf("expected due date %q, got %q", want, *fresh.DueDate)
	}
	return nil
}

func (w *projectWorld) theProjectNoLongerExists(ctx context.Context, name string) error {
	count, err := w.projectStore.CountByName(name)
	if err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("expected Project %q to be deleted, found %d record(s)", name, count)
	}
	return nil
}

func (w *projectWorld) theProjectStillExists(ctx context.Context, name string) error {
	count, err := w.projectStore.CountByName(name)
	if err != nil {
		return err
	}
	if count < 1 {
		return fmt.Errorf("expected Project %q to still exist, found none", name)
	}
	return nil
}

func (w *projectWorld) noTasksFromTheProjectRemain(ctx context.Context) error {
	tasks, err := w.projectStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	if len(tasks) != 0 {
		return fmt.Errorf("expected all Tasks to be deleted, found %d", len(tasks))
	}
	return nil
}

func (w *projectWorld) theOpenTaskStillHasStateOpen(ctx context.Context) error {
	tasks, err := w.projectStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t.ID == w.openTask.ID {
			if t.State != domain.StateOpen {
				return fmt.Errorf("Open Task state changed: expected %q, got %q", domain.StateOpen, t.State)
			}
			return nil
		}
	}
	return fmt.Errorf("Open Task with ID %d not found", w.openTask.ID)
}

func (w *projectWorld) theDoneTaskStillHasStateDone(ctx context.Context) error {
	tasks, err := w.projectStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t.ID == w.doneTask.ID {
			if t.State != domain.StateDone {
				return fmt.Errorf("Done Task state changed: expected %q, got %q", domain.StateDone, t.State)
			}
			return nil
		}
	}
	return fmt.Errorf("Done Task with ID %d not found", w.doneTask.ID)
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeScenario(w *projectWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Given
		sc.Step(`^no Projects exist$`, w.noProjectsExist)
		sc.Step(`^a Project named "([^"]*)" exists$`, w.aProjectNamedExists)
		sc.Step(`^a Project named "([^"]*)" exists with description "([^"]*)"$`, w.aProjectNamedExistsWithDescription)
		sc.Step(`^a Project named "([^"]*)" exists with two Tasks$`, w.aProjectNamedExistsWithTwoTasks)
		sc.Step(`^an Open Project named "([^"]*)" exists$`, w.anOpenProjectNamedExists)
		sc.Step(`^a Closed Project named "([^"]*)" exists$`, w.aClosedProjectNamedExists)
		sc.Step(`^the following Projects exist:$`, w.theFollowingProjectsExist)
		sc.Step(`^the Project has an Open Task and a Done Task$`, w.theProjectHasAnOpenTaskAndADoneTask)

		// When
		sc.Step(`^the user creates a Project with the name "([^"]*)"$`, w.theUserCreatesAProjectWithNameOnly)
		sc.Step(`^the user creates a Project with the name "([^"]*)" and description "([^"]*)"$`, w.theUserCreatesAProjectWithNameAndDescription)
		sc.Step(`^the user creates a Project with the name "([^"]*)" and due date "([^"]*)"$`, w.theUserCreatesAProjectWithNameAndDueDate)
		sc.Step(`^the user views the Project list$`, w.theUserViewsTheProjectList)
		sc.Step(`^the user views the details of "([^"]*)"$`, w.theUserViewsTheDetailsOf)
		sc.Step(`^the user updates the Project name to "([^"]*)", description to "([^"]*)", and due date to "([^"]*)"$`, w.theUserUpdatesTheProject)
		sc.Step(`^the user closes the Project$`, w.theUserClosesTheProject)
		sc.Step(`^the user reopens the Project$`, w.theUserReopensTheProject)
		sc.Step(`^the user requests to delete the Project$`, w.theUserRequestsToDeleteTheProject)
		sc.Step(`^the user confirms the deletion$`, w.theUserConfirmsTheDeletion)
		sc.Step(`^the user cancels the deletion$`, w.theUserCancelsTheDeletion)

		// Then
		sc.Step(`^a Project named "([^"]*)" exists$`, w.aProjectNamedExistsAssertion)
		sc.Step(`^the Project has state Open$`, w.theProjectHasStateOpen)
		sc.Step(`^the Project has state Closed$`, w.theProjectHasStateClosed)
		sc.Step(`^a Project named "([^"]*)" exists with description "([^"]*)"$`, w.aProjectNamedExistsWithDescriptionAssertion)
		sc.Step(`^a Project named "([^"]*)" exists with due date "([^"]*)"$`, w.aProjectNamedExistsWithDueDateAssertion)
		sc.Step(`^two Projects named "([^"]*)" exist$`, w.twoProjectsNamedExist)
		sc.Step(`^all three Projects are shown$`, w.allThreeProjectsAreShown)
		sc.Step(`^the Project name "([^"]*)" is shown$`, w.theProjectNameIsShown)
		sc.Step(`^the description "([^"]*)" is shown$`, w.theDescriptionIsShown)
		sc.Step(`^the Project has name "([^"]*)"$`, w.theProjectHasName)
		sc.Step(`^the Project has description "([^"]*)"$`, w.theProjectHasDescription)
		sc.Step(`^the Project has due date "([^"]*)"$`, w.theProjectHasDueDate)
		sc.Step(`^the Project "([^"]*)" no longer exists$`, w.theProjectNoLongerExists)
		sc.Step(`^the Project "([^"]*)" still exists$`, w.theProjectStillExists)
		sc.Step(`^no Tasks from the Project remain$`, w.noTasksFromTheProjectRemain)
		sc.Step(`^the Open Task still has state Open$`, w.theOpenTaskStillHasStateOpen)
		sc.Step(`^the Done Task still has state Done$`, w.theDoneTaskStillHasStateDone)
	}
}

func TestProjectCRUD(t *testing.T) {
	// Resolve the feature file path relative to the repo root.
	// featurePath := "../../.craft/features/project-crud.feature"
	// if _, err := os.Stat(featurePath); os.IsNotExist(err) {
	// 	t.Fatalf("feature file not found at %s", featurePath)
	// }

	suite := godog.TestSuite{
		Name: "project-crud",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newProjectWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeScenario(w)(sc)
		},
		Options: &godog.Options{
			Format: "pretty",
			// Paths:    []string{featurePath},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
