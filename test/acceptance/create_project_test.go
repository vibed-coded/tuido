package acceptance_test

// Acceptance tests for Feature: Create Project
// Gherkin source: features/create-project.feature
//
// These tests exercise the full vertical slice:
//   tui.DashboardModel (ctrl+p key) → tui.CreateProjectFormModel
//   → tui.CreateProjectFormModel (enter/escape) → tui.DashboardModel
//   → store.ProjectStore (Create) → SQLite persistence
//
// Each scenario gets a fresh createProjectWorld via newCreateProjectWorld(t).
//
// Step theActiveDashboardIsShown is defined in active_dashboard_test.go on
// dashboardWorld.  Because this suite uses its own world type (createProjectWorld),
// it delegates to a shared helper rather than importing dashboardWorld directly.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/store"
	"github.com/vibed-coded/tuido/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

// --------------------------------------------------------------------------
// Test world
// --------------------------------------------------------------------------

type createProjectWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore

	// model is the current Bubble Tea model under test (may be DashboardModel or
	// CreateProjectFormModel depending on the step being executed).
	model tea.Model

	// projectCountBefore is captured before a submit action so "no new Project
	// has been saved" assertions can compare before/after.
	projectCountBefore int
}

func newCreateProjectWorld(t *testing.T) *createProjectWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &createProjectWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
	}
}

// --------------------------------------------------------------------------
// Background step
// --------------------------------------------------------------------------

// Background: Given the Active Dashboard is open
func (w *createProjectWorld) theActiveDashboardIsOpen(ctx context.Context) error {
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("list open projects for Active Dashboard: %w", err)
	}
	m := tui.NewDashboardModel(rows)
	w.model = m
	return nil
}

// --------------------------------------------------------------------------
// Given steps
// --------------------------------------------------------------------------

// Scenario: New Project appears on the Active Dashboard after save
// Scenario: Tab moves focus to the next field
// Scenario: Escape cancels the form and discards input
// Scenario: Submitting with an empty name keeps the form open
// Scenario: Submitting with an invalid due date keeps the form open
// Given the Create Project form is open
func (w *createProjectWorld) theCreateProjectFormIsOpen(ctx context.Context) error {
	ctrlP := tea.KeyMsg{Type: tea.KeyCtrlP}
	updated, _ := w.model.Update(ctrlP)
	w.model = updated

	form, ok := w.model.(interface{ IsCreateProjectForm() bool })
	if !ok {
		return fmt.Errorf("expected model to implement IsCreateProjectForm() after ctrl+p, got %T", w.model)
	}
	if !form.IsCreateProjectForm() {
		return fmt.Errorf("expected Create Project form to be open, got a model that reports IsCreateProjectForm() = false")
	}
	return nil
}

// And the name field contains "API Refactor" (and "Abandoned Project", "Launch Plan")
func (w *createProjectWorld) theNameFieldContains(ctx context.Context, name string) error {
	// Type each character of name into the form via KeyRunes messages.
	for _, r := range name {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		updated, _ := w.model.Update(msg)
		w.model = updated
	}
	return nil
}

// And the name field is empty — the form starts with an empty name; this step
// is a guard that the form has not been populated.
func (w *createProjectWorld) theNameFieldIsEmpty(ctx context.Context) error {
	namer, ok := w.model.(interface{ NameValue() string })
	if !ok {
		return fmt.Errorf("expected model to implement NameValue(), got %T", w.model)
	}
	if namer.NameValue() != "" {
		return fmt.Errorf("expected name field to be empty, got %q", namer.NameValue())
	}
	return nil
}

// And focus is on the name field
func (w *createProjectWorld) focusIsOnTheNameField(ctx context.Context) error {
	// The form starts with focus on the name field by default. This step just
	// verifies that invariant.
	type focusedFielder interface {
		FocusedField() tui.FormField
	}
	ff, ok := w.model.(focusedFielder)
	if !ok {
		return fmt.Errorf("expected model to implement FocusedField(), got %T", w.model)
	}
	if ff.FocusedField() != tui.FieldName {
		return fmt.Errorf("expected focus on name field, got %v", ff.FocusedField())
	}
	return nil
}

// And the due date field contains "not-a-date"
func (w *createProjectWorld) theDueDateFieldContains(ctx context.Context, value string) error {
	// Navigate to the due date field (two tabs from name field) then type.
	tab := tea.KeyMsg{Type: tea.KeyTab}
	for i := 0; i < 2; i++ {
		updated, _ := w.model.Update(tab)
		w.model = updated
	}
	for _, r := range value {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		updated, _ := w.model.Update(msg)
		w.model = updated
	}
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// Scenario: ctrl+p opens the Create Project form
// When the developer presses ctrl+p
func (w *createProjectWorld) theDeveloperPressesCtrlP(ctx context.Context) error {
	ctrlP := tea.KeyMsg{Type: tea.KeyCtrlP}
	updated, _ := w.model.Update(ctrlP)
	w.model = updated
	return nil
}

// When the developer submits the form
func (w *createProjectWorld) theDeveloperSubmitsTheForm(ctx context.Context) error {
	// Capture project count before submit for "no new Project" assertions.
	projects, err := w.projectStore.List()
	if err != nil {
		return fmt.Errorf("count projects before submit: %w", err)
	}
	w.projectCountBefore = len(projects)

	enter := tea.KeyMsg{Type: tea.KeyEnter}
	updated, cmd := w.model.Update(enter)
	w.model = updated

	// The form may return a Cmd that carries the store operation. Execute it
	// and feed the resulting message back into the model so the transition
	// completes synchronously in the test.
	if cmd != nil {
		msg := cmd()
		if msg != nil {
			updated2, _ := w.model.Update(msg)
			w.model = updated2
		}
	}
	return nil
}

// When the developer presses tab
func (w *createProjectWorld) theDeveloperPressesTab(ctx context.Context) error {
	tab := tea.KeyMsg{Type: tea.KeyTab}
	updated, _ := w.model.Update(tab)
	w.model = updated
	return nil
}

// When the developer presses escape
func (w *createProjectWorld) theDeveloperPressesEscape(ctx context.Context) error {
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	updated, _ := w.model.Update(esc)
	w.model = updated
	return nil
}

// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Scenario: New Project appears on the Active Dashboard after save / Escape cancels
// Then the Active Dashboard is shown
//
// NOTE: The step regex `^the Active Dashboard is shown$` is already registered
// in active_dashboard_test.go on dashboardWorld.  Because createProjectWorld is
// a distinct type in the same package, we register it independently here under
// the same regex — godog dispatches by scenario initializer, not globally.
func (w *createProjectWorld) theActiveDashboardIsShownCreateProject(ctx context.Context) error {
	dashboard, ok := w.model.(interface{ IsActiveDashboard() bool })
	if !ok {
		return fmt.Errorf("expected model to implement IsActiveDashboard(), got %T", w.model)
	}
	if !dashboard.IsActiveDashboard() {
		return fmt.Errorf("expected Active Dashboard to be shown, but IsActiveDashboard() returned false")
	}
	return nil
}

// Then a Project named "API Refactor" is listed on the Active Dashboard
func (w *createProjectWorld) aProjectNamedIsListedOnTheActiveDashboard(ctx context.Context, name string) error {
	// Reload the Active Dashboard from the store to ensure persistence happened.
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("list open projects after save: %w", err)
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if !strings.Contains(view, name) {
		return fmt.Errorf("expected Active Dashboard to list Project %q; view:\n%s", name, view)
	}
	return nil
}

// Then the Create Project form is open
func (w *createProjectWorld) theCreateProjectFormIsOpenAssertion(ctx context.Context) error {
	form, ok := w.model.(interface{ IsCreateProjectForm() bool })
	if !ok {
		return fmt.Errorf("expected model to implement IsCreateProjectForm(), got %T", w.model)
	}
	if !form.IsCreateProjectForm() {
		return fmt.Errorf("expected Create Project form to be open")
	}
	return nil
}

// Then the Create Project form has a required name field
func (w *createProjectWorld) theCreateProjectFormHasARequiredNameField(ctx context.Context) error {
	f, ok := w.model.(interface{ HasNameField() bool })
	if !ok {
		return fmt.Errorf("expected model to implement HasNameField(), got %T", w.model)
	}
	if !f.HasNameField() {
		return fmt.Errorf("expected Create Project form to have a name field")
	}
	return nil
}

// Then the Create Project form has an optional description field
func (w *createProjectWorld) theCreateProjectFormHasAnOptionalDescriptionField(ctx context.Context) error {
	f, ok := w.model.(interface{ HasDescriptionField() bool })
	if !ok {
		return fmt.Errorf("expected model to implement HasDescriptionField(), got %T", w.model)
	}
	if !f.HasDescriptionField() {
		return fmt.Errorf("expected Create Project form to have a description field")
	}
	return nil
}

// Then the Create Project form has an optional due date field
func (w *createProjectWorld) theCreateProjectFormHasAnOptionalDueDateField(ctx context.Context) error {
	f, ok := w.model.(interface{ HasDueDateField() bool })
	if !ok {
		return fmt.Errorf("expected model to implement HasDueDateField(), got %T", w.model)
	}
	if !f.HasDueDateField() {
		return fmt.Errorf("expected Create Project form to have a due date field")
	}
	return nil
}

// Then focus moves to the description field
func (w *createProjectWorld) focusMovesToTheDescriptionField(ctx context.Context) error {
	type focusedFielder interface {
		FocusedField() tui.FormField
	}
	ff, ok := w.model.(focusedFielder)
	if !ok {
		return fmt.Errorf("expected model to implement FocusedField(), got %T", w.model)
	}
	if ff.FocusedField() != tui.FieldDescription {
		return fmt.Errorf("expected focus on description field, got %v", ff.FocusedField())
	}
	return nil
}

// Then no Project named "Abandoned Project" is listed on the Active Dashboard
func (w *createProjectWorld) noProjectNamedIsListedOnTheActiveDashboard(ctx context.Context, name string) error {
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return fmt.Errorf("list open projects: %w", err)
	}
	m := tui.NewDashboardModel(rows)
	view := m.View()
	if strings.Contains(view, name) {
		return fmt.Errorf("expected Project %q NOT to be listed on the Active Dashboard; view:\n%s", name, view)
	}
	return nil
}

// Then the Create Project form is still open
func (w *createProjectWorld) theCreateProjectFormIsStillOpen(ctx context.Context) error {
	return w.theCreateProjectFormIsOpenAssertion(ctx)
}

// Then no new Project has been saved
func (w *createProjectWorld) noNewProjectHasBeenSaved(ctx context.Context) error {
	projects, err := w.projectStore.List()
	if err != nil {
		return fmt.Errorf("list projects after submit: %w", err)
	}
	if len(projects) != w.projectCountBefore {
		return fmt.Errorf(
			"expected no new Project to be saved (count was %d before submit, now %d)",
			w.projectCountBefore, len(projects),
		)
	}
	return nil
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeCreateProjectScenario(w *createProjectWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Background
		sc.Step(`^the Active Dashboard is open$`, w.theActiveDashboardIsOpen)

		// Given
		sc.Step(`^the Create Project form is open$`, w.theCreateProjectFormIsOpen)
		sc.Step(`^the name field contains "([^"]*)"$`, w.theNameFieldContains)
		sc.Step(`^the name field is empty$`, w.theNameFieldIsEmpty)
		sc.Step(`^focus is on the name field$`, w.focusIsOnTheNameField)
		sc.Step(`^the due date field contains "([^"]*)"$`, w.theDueDateFieldContains)

		// When
		sc.Step(`^the developer presses ctrl\+p$`, w.theDeveloperPressesCtrlP)
		sc.Step(`^the developer submits the form$`, w.theDeveloperSubmitsTheForm)
		sc.Step(`^the developer presses tab$`, w.theDeveloperPressesTab)
		sc.Step(`^the developer presses escape$`, w.theDeveloperPressesEscape)

		// Then
		sc.Step(`^the Active Dashboard is shown$`, w.theActiveDashboardIsShownCreateProject)
		sc.Step(`^a Project named "([^"]*)" is listed on the Active Dashboard$`, w.aProjectNamedIsListedOnTheActiveDashboard)
		sc.Step(`^the Create Project form is open$`, w.theCreateProjectFormIsOpenAssertion)
		sc.Step(`^the Create Project form has a required name field$`, w.theCreateProjectFormHasARequiredNameField)
		sc.Step(`^the Create Project form has an optional description field$`, w.theCreateProjectFormHasAnOptionalDescriptionField)
		sc.Step(`^the Create Project form has an optional due date field$`, w.theCreateProjectFormHasAnOptionalDueDateField)
		sc.Step(`^focus moves to the description field$`, w.focusMovesToTheDescriptionField)
		sc.Step(`^no Project named "([^"]*)" is listed on the Active Dashboard$`, w.noProjectNamedIsListedOnTheActiveDashboard)
		sc.Step(`^the Create Project form is still open$`, w.theCreateProjectFormIsStillOpen)
		sc.Step(`^no new Project has been saved$`, w.noNewProjectHasBeenSaved)
	}
}

func TestCreateProject(t *testing.T) {
	suite := godog.TestSuite{
		Name: "create-project",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newCreateProjectWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeCreateProjectScenario(w)(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../features/create-project.feature"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}
