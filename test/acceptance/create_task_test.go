package acceptance_test

// Acceptance tests for Feature: Create Task
// Gherkin source: features/create-task.feature
//
// These tests exercise the full vertical slice:
//   tui.ProjectDetailModel (ctrl+c key) → tui.CreateTaskFormModel
//   → tui.CreateTaskFormModel (enter/escape) → tui.ProjectDetailModel
//   → store.ProjectStore.CreateTask (SQLite persistence)
//
// Each scenario receives a fresh createTaskWorld via newCreateTaskWorld(t).
// AppModel is used for all scenarios so navigation commands route correctly.
// The per-world godog pattern follows test/acceptance/project_detail_view_test.go.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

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

type createTaskWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore
	taskStore    *store.TaskStore

	// app is the AppModel used for all navigation scenarios.
	app *tui.AppModel

	// currentProject is the seeded Project under test.
	currentProject *domain.Project

	// taskCountBefore is captured before a submit action so
	// "no new Task has been saved" assertions can compare before/after.
	taskCountBefore int
}

func newCreateTaskWorld(t *testing.T) *createTaskWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &createTaskWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
		taskStore:    store.NewTaskStore(db),
	}
}

// --------------------------------------------------------------------------
// World helpers
// --------------------------------------------------------------------------

// seedProjectAndNavigateToDetail seeds a Project, initialises the AppModel,
// and navigates to the Project Detail View.
func (w *createTaskWorld) seedProjectAndNavigateToDetail(t interface {
	Helper()
	Fatalf(string, ...interface{})
}) error {
	var err error
	w.currentProject, err = w.projectStore.Create("Sprint 1", "", nil)
	if err != nil {
		return fmt.Errorf("seed project: %w", err)
	}

	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("list open projects: %w", err)
	}
	app := tui.NewAppModelWithStore(rows, w.projectStore)
	w.app = &app

	// Press Enter to navigate from the Active Dashboard to the Project Detail View.
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := w.app.Update(enterMsg)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	if !w.app.IsShowingProjectDetailView() {
		return fmt.Errorf("expected AppModel to be showing the Project Detail View after pressing Enter")
	}
	return nil
}

// --------------------------------------------------------------------------
// Background step
// --------------------------------------------------------------------------

// Background: Given the Project Detail View is open
func (w *createTaskWorld) theProjectDetailViewIsOpen(ctx context.Context) error {
	var err error
	w.currentProject, err = w.projectStore.Create("Sprint 1", "", nil)
	if err != nil {
		return fmt.Errorf("seed project for background: %w", err)
	}

	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("list open projects for background: %w", err)
	}
	app := tui.NewAppModelWithStore(rows, w.projectStore)
	w.app = &app

	// Navigate to Project Detail View.
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updated, _ := w.app.Update(enterMsg)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	if !w.app.IsShowingProjectDetailView() {
		return fmt.Errorf("expected AppModel to be showing the Project Detail View after pressing Enter")
	}
	return nil
}

// --------------------------------------------------------------------------
// Given steps
// --------------------------------------------------------------------------

// Scenario: New Task appears at the bottom after save
// Scenario: j moves focus to the next field
// Scenario: k moves focus to the previous field
// Scenario: Escape cancels the form
// Scenario: Submitting with an empty name keeps the form open
// Given the Create Task form is open
func (w *createTaskWorld) theCreateTaskFormIsOpen(ctx context.Context) error {
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, _ := w.app.Update(ctrlC)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}

	if !w.app.IsShowingCreateTaskForm() {
		return fmt.Errorf("expected AppModel to be showing the Create Task form after ctrl+c, IsShowingCreateTaskForm() returned false")
	}
	return nil
}

// Given the name field contains "Write integration tests" (and "Abandoned Task")
func (w *createTaskWorld) theNameFieldContainsTask(ctx context.Context, name string) error {
	for _, r := range name {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		updated, _ := w.app.Update(msg)
		if a, ok := updated.(tui.AppModel); ok {
			w.app = &a
		}
	}
	return nil
}

// Given the name field is empty
func (w *createTaskWorld) theNameFieldIsEmptyTask(ctx context.Context) error {
	// The form starts with an empty name field by default.
	// Assert this invariant via the form model's NameValue() method.
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if form.NameValue() != "" {
		return fmt.Errorf("expected name field to be empty, got %q", form.NameValue())
	}
	return nil
}

// Given focus is on the name field
func (w *createTaskWorld) focusIsOnTheTaskNameField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if form.FocusedTaskField() != tui.TaskFieldName {
		return fmt.Errorf("expected focus on name field, got %v", form.FocusedTaskField())
	}
	return nil
}

// Given focus is on the description field
func (w *createTaskWorld) focusIsOnTheTaskDescriptionField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if form.FocusedTaskField() != tui.TaskFieldDescription {
		return fmt.Errorf("expected focus on description field, got %v", form.FocusedTaskField())
	}
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// Scenario: ctrl+c opens the Create Task form
// When the developer presses ctrl+c
func (w *createTaskWorld) theDeveloperPressesCtrlC(ctx context.Context) error {
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}
	updated, _ := w.app.Update(ctrlC)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	return nil
}

// When the developer submits the form
func (w *createTaskWorld) theDeveloperSubmitsTheTaskForm(ctx context.Context) error {
	// Capture task count before submit.
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return fmt.Errorf("count tasks before submit: %w", err)
	}
	w.taskCountBefore = len(tasks)

	enter := tea.KeyMsg{Type: tea.KeyEnter}
	updated, cmd := w.app.Update(enter)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}

	// The form may return a Cmd that carries the store operation. Execute it
	// and feed the resulting message back so the transition completes
	// synchronously in the test.
	if cmd != nil {
		msg := cmd()
		if msg != nil {
			updated2, _ := w.app.Update(msg)
			if a, ok := updated2.(tui.AppModel); ok {
				w.app = &a
			}
		}
	}
	return nil
}

// When the developer presses j
func (w *createTaskWorld) theDeveloperPressesJ(ctx context.Context) error {
	jMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	updated, _ := w.app.Update(jMsg)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	return nil
}

// When the developer presses k
func (w *createTaskWorld) theDeveloperPressesK(ctx context.Context) error {
	kMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	updated, _ := w.app.Update(kMsg)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	return nil
}

// When the developer presses escape
func (w *createTaskWorld) theDeveloperPressesEscapeTask(ctx context.Context) error {
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	updated, _ := w.app.Update(esc)
	if a, ok := updated.(tui.AppModel); ok {
		w.app = &a
	}
	return nil
}

// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Scenario: ctrl+c opens the Create Task form
// Scenario: Create Task form exposes name, description, and priority fields
// Then the Create Task form is open
func (w *createTaskWorld) theCreateTaskFormIsOpenAssertion(ctx context.Context) error {
	if !w.app.IsShowingCreateTaskForm() {
		return fmt.Errorf("expected AppModel to be showing the Create Task form, IsShowingCreateTaskForm() returned false")
	}
	return nil
}

// Then the Project Detail View is shown
func (w *createTaskWorld) theProjectDetailViewIsShown(ctx context.Context) error {
	if !w.app.IsShowingProjectDetailView() {
		return fmt.Errorf("expected AppModel to be showing the Project Detail View")
	}
	return nil
}

// Then a Task named "Write integration tests" is listed at the bottom of the Task list
func (w *createTaskWorld) aTaskNamedIsListedAtTheBottomOfTheTaskList(ctx context.Context, name string) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return fmt.Errorf("fetch tasks after save: %w", err)
	}
	if len(tasks) == 0 {
		return fmt.Errorf("expected at least one Task in Project after save, got none")
	}
	last := tasks[len(tasks)-1]
	if last.Name != name {
		return fmt.Errorf("expected last Task to be named %q, got %q", name, last.Name)
	}
	// Also verify the Project Detail View renders the Task name.
	detail := w.app.ActiveProjectDetailModel()
	if detail == nil {
		return fmt.Errorf("expected AppModel to be showing the Project Detail View after save")
	}
	view := detail.View()
	if !strings.Contains(view, name) {
		return fmt.Errorf("expected Project Detail View to contain task name %q after save, got:\n%s", name, view)
	}
	return nil
}

// Then the Task named "Write integration tests" has state Open
func (w *createTaskWorld) theTaskNamedHasStateOpen(ctx context.Context, name string) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return fmt.Errorf("fetch tasks: %w", err)
	}
	for _, t := range tasks {
		if t.Name == name {
			if t.State != domain.StateOpen {
				return fmt.Errorf("expected Task %q to have state Open, got %q", name, t.State)
			}
			return nil
		}
	}
	return fmt.Errorf("Task named %q not found in Project", name)
}

// Then the Create Task form has a required name field
func (w *createTaskWorld) theCreateTaskFormHasARequiredNameField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if !form.HasNameField() {
		return fmt.Errorf("expected Create Task form to have a name field")
	}
	return nil
}

// Then the Create Task form has an optional description field
func (w *createTaskWorld) theCreateTaskFormHasAnOptionalDescriptionField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if !form.HasDescriptionField() {
		return fmt.Errorf("expected Create Task form to have a description field")
	}
	return nil
}

// Then the Create Task form has an optional priority field
func (w *createTaskWorld) theCreateTaskFormHasAnOptionalPriorityField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if !form.HasPriorityField() {
		return fmt.Errorf("expected Create Task form to have a priority field")
	}
	return nil
}

// Then focus moves to the description field
func (w *createTaskWorld) focusMovesToTheTaskDescriptionField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if form.FocusedTaskField() != tui.TaskFieldDescription {
		return fmt.Errorf("expected focus on description field, got %v", form.FocusedTaskField())
	}
	return nil
}

// Then focus moves to the name field
func (w *createTaskWorld) focusMovesToTheTaskNameField(ctx context.Context) error {
	form := w.app.ActiveCreateTaskFormModel()
	if form == nil {
		return fmt.Errorf("expected AppModel to be showing the Create Task form")
	}
	if form.FocusedTaskField() != tui.TaskFieldName {
		return fmt.Errorf("expected focus on name field, got %v", form.FocusedTaskField())
	}
	return nil
}

// Then no Task named "Abandoned Task" has been saved
func (w *createTaskWorld) noTaskNamedHasBeenSaved(ctx context.Context, name string) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return fmt.Errorf("fetch tasks: %w", err)
	}
	for _, t := range tasks {
		if t.Name == name {
			return fmt.Errorf("expected Task %q NOT to be saved, but found it in the Project", name)
		}
	}
	return nil
}

// Then the Create Task form is still open
func (w *createTaskWorld) theCreateTaskFormIsStillOpen(ctx context.Context) error {
	return w.theCreateTaskFormIsOpenAssertion(ctx)
}

// Then no new Task has been saved
func (w *createTaskWorld) noNewTaskHasBeenSaved(ctx context.Context) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return fmt.Errorf("fetch tasks after submit: %w", err)
	}
	if len(tasks) != w.taskCountBefore {
		return fmt.Errorf(
			"expected no new Task to be saved (count was %d before submit, now %d)",
			w.taskCountBefore, len(tasks),
		)
	}
	return nil
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeCreateTaskScenario(w *createTaskWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Background
		sc.Step(`^the Project Detail View is open$`, w.theProjectDetailViewIsOpen)

		// Given
		sc.Step(`^the Create Task form is open$`, w.theCreateTaskFormIsOpen)
		sc.Step(`^the name field contains "([^"]*)"$`, w.theNameFieldContainsTask)
		sc.Step(`^the name field is empty$`, w.theNameFieldIsEmptyTask)
		sc.Step(`^focus is on the name field$`, w.focusIsOnTheTaskNameField)
		sc.Step(`^focus is on the description field$`, w.focusIsOnTheTaskDescriptionField)

		// When
		sc.Step(`^the developer presses ctrl\+c$`, w.theDeveloperPressesCtrlC)
		sc.Step(`^the developer submits the form$`, w.theDeveloperSubmitsTheTaskForm)
		sc.Step(`^the developer presses j$`, w.theDeveloperPressesJ)
		sc.Step(`^the developer presses k$`, w.theDeveloperPressesK)
		sc.Step(`^the developer presses escape$`, w.theDeveloperPressesEscapeTask)

		// Then
		sc.Step(`^the Create Task form is open$`, w.theCreateTaskFormIsOpenAssertion)
		sc.Step(`^the Project Detail View is shown$`, w.theProjectDetailViewIsShown)
		sc.Step(`^a Task named "([^"]*)" is listed at the bottom of the Task list$`, w.aTaskNamedIsListedAtTheBottomOfTheTaskList)
		sc.Step(`^the Task named "([^"]*)" has state Open$`, w.theTaskNamedHasStateOpen)
		sc.Step(`^the Create Task form has a required name field$`, w.theCreateTaskFormHasARequiredNameField)
		sc.Step(`^the Create Task form has an optional description field$`, w.theCreateTaskFormHasAnOptionalDescriptionField)
		sc.Step(`^the Create Task form has an optional priority field$`, w.theCreateTaskFormHasAnOptionalPriorityField)
		sc.Step(`^focus moves to the description field$`, w.focusMovesToTheTaskDescriptionField)
		sc.Step(`^focus moves to the name field$`, w.focusMovesToTheTaskNameField)
		sc.Step(`^no Task named "([^"]*)" has been saved$`, w.noTaskNamedHasBeenSaved)
		sc.Step(`^the Create Task form is still open$`, w.theCreateTaskFormIsStillOpen)
		sc.Step(`^no new Task has been saved$`, w.noNewTaskHasBeenSaved)
	}
}

func TestCreateTask(t *testing.T) {
	suite := godog.TestSuite{
		Name: "create-task",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newCreateTaskWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeCreateTaskScenario(w)(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../features/create-task.feature"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
