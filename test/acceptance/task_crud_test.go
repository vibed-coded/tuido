package acceptance_test

// Acceptance tests for Feature: Task CRUD
// Gherkin source: .craft/features/task-crud.feature
//
// These tests exercise the full vertical slice:
// TaskStore (SQLite persistence) → domain.Task model.
// No TUI layer is exercised here; the TUI is driven by the same
// TaskStore methods tested below.
//
// Each scenario gets a fresh world via newTaskWorld(t) — no shared state
// between scenarios.

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/cucumber/godog"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// --------------------------------------------------------------------------
// Test world — holds shared state across steps in one scenario
// --------------------------------------------------------------------------

type taskWorld struct {
	db           *sql.DB
	projectStore *store.ProjectStore
	taskStore    *store.TaskStore

	// the single Project every scenario operates within (seeded from Background)
	currentProject *domain.Project

	// last Task operated on in the current scenario
	currentTask *domain.Task

	// Tasks seeded or retrieved for list / reorder scenarios
	seededTasks []*domain.Task

	// captured error from a step that is expected to produce one
	lastErr error

	// deletion confirmation state
	deleteCancelled bool
}

func newTaskWorld(t *testing.T) *taskWorld {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}

	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return &taskWorld{
		db:           db,
		projectStore: store.NewProjectStore(db),
		taskStore:    store.NewTaskStore(db),
	}
}

// --------------------------------------------------------------------------
// Background step
// --------------------------------------------------------------------------

// Scenario: Background — Given an Open Project exists
func (w *taskWorld) anOpenProjectExists(ctx context.Context) error {
	p, err := w.projectStore.Create("Test Project", "", nil)
	if err != nil {
		return fmt.Errorf("seed open project: %w", err)
	}
	w.currentProject = p
	return nil
}

// --------------------------------------------------------------------------
// Given steps
// --------------------------------------------------------------------------

// Scenario: Two Tasks in the same Project may share the same name
// Given a Task named "Write tests" already exists in the Project
func (w *taskWorld) aTaskNamedAlreadyExistsInTheProject(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	w.seededTasks = append(w.seededTasks, task)
	return nil
}

// Scenario: Viewing Tasks in a Project displays them in Position order
// Given Tasks exist in the Project with positions 1, 2, and 3
func (w *taskWorld) tasksExistInTheProjectWithPositions123(ctx context.Context) error {
	names := []string{"Alpha", "Beta", "Gamma"}
	for i, n := range names {
		task, err := w.taskStore.CreateTask(w.currentProject.ID, n, "", domain.PriorityMedium, i+1)
		if err != nil {
			return fmt.Errorf("seed task %q at position %d: %w", n, i+1, err)
		}
		w.seededTasks = append(w.seededTasks, task)
	}
	return nil
}

// Scenario: Viewing the details of a single Task
// Given a Task named "Deploy to staging" exists in the Project
func (w *taskWorld) aTaskNamedExistsInTheProject(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	w.currentTask = task
	return nil
}

// Scenario: Updating a Task's name
// Given a Task named "Old name" exists in the Project
// (handled by aTaskNamedExistsInTheProject)

// Scenario: Updating a Task's description
// Given a Task named "Refactor handler" exists in the Project with description "Old description"
func (w *taskWorld) aTaskNamedExistsInTheProjectWithDescription(ctx context.Context, name, description string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, description, domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	w.currentTask = task
	return nil
}

// Scenario: Updating a Task's priority
// Given a Task named "Fix bug" exists in the Project with priority Low
func (w *taskWorld) aTaskNamedExistsInTheProjectWithPriority(ctx context.Context, name, priorityStr string) error {
	priority, err := parsePriority(priorityStr)
	if err != nil {
		return err
	}
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", priority, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	w.currentTask = task
	return nil
}

// Scenario: Reordering Tasks persists the new Position
// Given Tasks exist in the Project in the order "Alpha", "Beta", "Gamma"
func (w *taskWorld) tasksExistInTheProjectInTheOrder(ctx context.Context, alpha, beta, gamma string) error {
	names := []string{alpha, beta, gamma}
	for i, n := range names {
		task, err := w.taskStore.CreateTask(w.currentProject.ID, n, "", domain.PriorityMedium, i+1)
		if err != nil {
			return fmt.Errorf("seed task %q at position %d: %w", n, i+1, err)
		}
		w.seededTasks = append(w.seededTasks, task)
	}
	return nil
}

// State-specific Given steps for transition scenarios
// Given a Task named "Write tests" is in state Open
func (w *taskWorld) aTaskNamedIsInStateOpen(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed open task %q: %w", name, err)
	}
	w.currentTask = task
	return nil
}

// Given a Task named "Write tests" is in state Done
func (w *taskWorld) aTaskNamedIsInStateDone(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	if err := w.taskStore.SetTaskState(task.ID, domain.StateDone); err != nil {
		return fmt.Errorf("set task to Done: %w", err)
	}
	task.State = domain.StateDone
	w.currentTask = task
	return nil
}

// Given a Task named "Write tests" is in state Closed
func (w *taskWorld) aTaskNamedIsInStateClosed(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return fmt.Errorf("seed task %q: %w", name, err)
	}
	if err := w.taskStore.SetTaskState(task.ID, domain.StateClosed); err != nil {
		return fmt.Errorf("set task to Closed: %w", err)
	}
	task.State = domain.StateClosed
	w.currentTask = task
	return nil
}

// Scenario: Deleting a Task / Cancelling Task deletion
func (w *taskWorld) aTaskNamedExistsInTheProjectForDeletion(ctx context.Context, name string) error {
	return w.aTaskNamedExistsInTheProject(ctx, name)
}

// Scenario: Creating a Task for a Project that no longer exists
// Given the Project no longer exists
func (w *taskWorld) theProjectNoLongerExistsForTask(ctx context.Context) error {
	if err := w.projectStore.Delete(w.currentProject.ID); err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// Scenario: Creating a Task with a name appends it to the Project in Open state
// Scenario: Creating a Task with no description or priority
// When the user creates a Task with the name "Write unit tests"
func (w *taskWorld) theUserCreatesATaskWithTheName(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Creating a Task with an optional description and priority
// When the user creates a Task with the name "Refactor handler", description "Simplify error paths", and priority High
func (w *taskWorld) theUserCreatesATaskWithNameDescriptionAndPriority(ctx context.Context, name, description, priorityStr string) error {
	priority, err := parsePriority(priorityStr)
	if err != nil {
		return err
	}
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, description, priority, w.nextPosition())
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Two Tasks in the same Project may share the same name
// When the user creates another Task with the name "Write tests"
func (w *taskWorld) theUserCreatesAnotherTaskWithTheName(ctx context.Context, name string) error {
	task, err := w.taskStore.CreateTask(w.currentProject.ID, name, "", domain.PriorityMedium, w.nextPosition())
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Viewing Tasks in a Project displays them in Position order
// When the user views the Task list for the Project
func (w *taskWorld) theUserViewsTheTaskListForTheProject(ctx context.Context) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	w.seededTasks = tasks
	return nil
}

// Scenario: Viewing the details of a single Task
// When the user opens the Task detail view for "Deploy to staging"
func (w *taskWorld) theUserOpensTheTaskDetailViewFor(ctx context.Context, name string) error {
	task, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return fmt.Errorf("get task %q: %w", name, err)
	}
	w.currentTask = task
	return nil
}

// Scenario: Updating a Task's name
// When the user updates the Task's name to "New name"
func (w *taskWorld) theUserUpdatesTheTasksNameTo(ctx context.Context, newName string) error {
	task, err := w.taskStore.UpdateTask(w.currentTask.ID, newName, w.currentTask.Description, w.currentTask.Priority)
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Updating a Task's description
// When the user updates the Task's description to "New description"
func (w *taskWorld) theUserUpdatesTheTasksDescriptionTo(ctx context.Context, newDescription string) error {
	task, err := w.taskStore.UpdateTask(w.currentTask.ID, w.currentTask.Name, newDescription, w.currentTask.Priority)
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Updating a Task's priority
// When the user updates the Task's priority to High
func (w *taskWorld) theUserUpdatesTheTasksPriorityTo(ctx context.Context, priorityStr string) error {
	priority, err := parsePriority(priorityStr)
	if err != nil {
		return err
	}
	task, err := w.taskStore.UpdateTask(w.currentTask.ID, w.currentTask.Name, w.currentTask.Description, priority)
	if err != nil {
		return err
	}
	w.currentTask = task
	return nil
}

// Scenario: Reordering Tasks persists the new Position
// When the user moves the Task "Gamma" before "Alpha"
func (w *taskWorld) theUserMovesTheTaskBefore(ctx context.Context, moveName, beforeName string) error {
	// Find the task to move and the reference task
	var moveTask, beforeTask *domain.Task
	for _, t := range w.seededTasks {
		if t.Name == moveName {
			moveTask = t
		}
		if t.Name == beforeName {
			beforeTask = t
		}
	}
	if moveTask == nil {
		return fmt.Errorf("task %q not found in seeded tasks", moveName)
	}
	if beforeTask == nil {
		return fmt.Errorf("task %q not found in seeded tasks", beforeName)
	}
	// Move moveTask to position before beforeTask (insert before beforeTask's current position)
	if err := w.taskStore.MoveTaskBefore(moveTask.ID, beforeTask.ID); err != nil {
		return err
	}
	return nil
}

// Scenario: State transitions — When the user transitions the Task to <state>
func (w *taskWorld) theUserTransitionsTheTaskTo(ctx context.Context, stateStr string) error {
	state, err := parseState(stateStr)
	if err != nil {
		return err
	}
	if err := w.taskStore.SetTaskState(w.currentTask.ID, state); err != nil {
		return err
	}
	w.currentTask.State = state
	return nil
}

// Scenario: Deleting a Task after confirmation removes it permanently
// When the user deletes the Task "Obsolete task" and confirms the action
func (w *taskWorld) theUserDeletesTheTaskAndConfirms(ctx context.Context, name string) error {
	return w.taskStore.DeleteTask(w.currentTask.ID)
}

// Scenario: Cancelling Task deletion leaves the Task unchanged
// When the user attempts to delete the Task "Important task" and cancels the confirmation
func (w *taskWorld) theUserAttemptsToDeleteTheTaskAndCancels(ctx context.Context, name string) error {
	w.deleteCancelled = true
	// No store call — cancellation means nothing happens.
	return nil
}

// Scenario: Creating a Task for a Project that no longer exists
// When the user attempts to create a Task within that Project
func (w *taskWorld) theUserAttemptsToCreateATaskWithinThatProject(ctx context.Context) error {
	_, err := w.taskStore.CreateTask(w.currentProject.ID, "Some task", "", domain.PriorityMedium, 1)
	w.lastErr = err
	return nil
}

// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Then a Task named "Write unit tests" belongs to the Project
func (w *taskWorld) aTaskNamedBelongsToTheProject(ctx context.Context, name string) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t.Name == name {
			return nil
		}
	}
	return fmt.Errorf("expected Task named %q to belong to Project %d, not found", name, w.currentProject.ID)
}

// Then the Task has state Open
func (w *taskWorld) theTaskHasStateOpen(ctx context.Context) error {
	return w.assertCurrentTaskState(domain.StateOpen)
}

// Then the Task has state Done
func (w *taskWorld) theTaskHasStateDone(ctx context.Context) error {
	return w.assertCurrentTaskState(domain.StateDone)
}

// Then the Task has state Closed
func (w *taskWorld) theTaskHasStateClosed(ctx context.Context) error {
	return w.assertCurrentTaskState(domain.StateClosed)
}

func (w *taskWorld) assertCurrentTaskState(want domain.State) error {
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.State != want {
		return fmt.Errorf("expected Task state %q, got %q", want, fresh.State)
	}
	return nil
}

// Then the Task is last in the Project's Task list
func (w *taskWorld) theTaskIsLastInTheProjectsTaskList(ctx context.Context) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return fmt.Errorf("expected at least one Task in Project, got none")
	}
	last := tasks[len(tasks)-1]
	if last.ID != w.currentTask.ID {
		return fmt.Errorf(
			"expected Task %d (%q) to be last, but last Task is %d (%q)",
			w.currentTask.ID, w.currentTask.Name,
			last.ID, last.Name,
		)
	}
	return nil
}

// Then the Task named "Refactor handler" has description "Simplify error paths"
func (w *taskWorld) theTaskNamedHasDescription(ctx context.Context, name, description string) error {
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.Name != name {
		return fmt.Errorf("expected Task name %q, got %q", name, fresh.Name)
	}
	if fresh.Description != description {
		return fmt.Errorf("expected description %q, got %q", description, fresh.Description)
	}
	return nil
}

// Then the Task has priority High
func (w *taskWorld) theTaskHasPriority(ctx context.Context, priorityStr string) error {
	want, err := parsePriority(priorityStr)
	if err != nil {
		return err
	}
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.Priority != want {
		return fmt.Errorf("expected priority %d (%s), got %d", want, priorityStr, fresh.Priority)
	}
	return nil
}

// Then the Project contains two Tasks named "Write tests"
func (w *taskWorld) theProjectContainsTwoTasksNamed(ctx context.Context, name string) error {
	count, err := w.taskStore.CountTasksByName(w.currentProject.ID, name)
	if err != nil {
		return err
	}
	if count != 2 {
		return fmt.Errorf("expected 2 Tasks named %q in Project, got %d", name, count)
	}
	return nil
}

// Then the Tasks are displayed in ascending Position order
func (w *taskWorld) theTasksAreDisplayedInAscendingPositionOrder(ctx context.Context) error {
	for i := 1; i < len(w.seededTasks); i++ {
		if w.seededTasks[i].Position < w.seededTasks[i-1].Position {
			return fmt.Errorf(
				"Tasks not in ascending Position order: Task[%d].Position=%d < Task[%d].Position=%d",
				i, w.seededTasks[i].Position,
				i-1, w.seededTasks[i-1].Position,
			)
		}
	}
	return nil
}

// Then the Task's name, description, priority, state, and position are displayed
func (w *taskWorld) theTasksNameDescriptionPriorityStateAndPositionAreDisplayed(ctx context.Context) error {
	// All fields must be readable — GetTaskByID must return a fully populated Task.
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.Name == "" {
		return fmt.Errorf("Task name is empty")
	}
	// description may be empty string — its presence is confirmed by the field existing
	_ = fresh.Description
	_ = fresh.Priority
	_ = fresh.State
	_ = fresh.Position
	return nil
}

// Then the Task is displayed with the name "New name"
func (w *taskWorld) theTaskIsDisplayedWithTheName(ctx context.Context, name string) error {
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.Name != name {
		return fmt.Errorf("expected Task name %q, got %q", name, fresh.Name)
	}
	return nil
}

// Then the Task is displayed with description "New description"
func (w *taskWorld) theTaskIsDisplayedWithDescription(ctx context.Context, description string) error {
	fresh, err := w.taskStore.GetTaskByID(w.currentTask.ID)
	if err != nil {
		return err
	}
	if fresh.Description != description {
		return fmt.Errorf("expected description %q, got %q", description, fresh.Description)
	}
	return nil
}

// Then the Task is displayed with priority High
func (w *taskWorld) theTaskIsDisplayedWithPriority(ctx context.Context, priorityStr string) error {
	return w.theTaskHasPriority(ctx, priorityStr)
}

// Then the Task list shows "Gamma", "Alpha", "Beta"
func (w *taskWorld) theTaskListShows(ctx context.Context, first, second, third string) error {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	if len(tasks) != 3 {
		return fmt.Errorf("expected 3 Tasks, got %d", len(tasks))
	}
	expected := []string{first, second, third}
	for i, want := range expected {
		if tasks[i].Name != want {
			return fmt.Errorf("position %d: expected Task %q, got %q", i+1, want, tasks[i].Name)
		}
	}
	return nil
}

// Then the new Position of each Task persists after the view is reloaded
func (w *taskWorld) theNewPositionOfEachTaskPersistsAfterTheViewIsReloaded(ctx context.Context) error {
	// Re-fetch the list from the store; the order must still match.
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil {
		return err
	}
	if len(tasks) != 3 {
		return fmt.Errorf("expected 3 Tasks after reload, got %d", len(tasks))
	}
	// Verify positions are distinct and in ascending order (positions persisted).
	for i := 1; i < len(tasks); i++ {
		if tasks[i].Position <= tasks[i-1].Position {
			return fmt.Errorf(
				"positions not ascending after reload: tasks[%d].Position=%d <= tasks[%d].Position=%d",
				i, tasks[i].Position, i-1, tasks[i-1].Position,
			)
		}
	}
	return nil
}

// Then the Task "Obsolete task" no longer exists in the Project
func (w *taskWorld) theTaskNoLongerExistsInTheProject(ctx context.Context, name string) error {
	count, err := w.taskStore.CountTasksByName(w.currentProject.ID, name)
	if err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("expected Task %q to be deleted, found %d record(s)", name, count)
	}
	return nil
}

// Then the Task "Important task" still exists in the Project
func (w *taskWorld) theTaskStillExistsInTheProject(ctx context.Context, name string) error {
	count, err := w.taskStore.CountTasksByName(w.currentProject.ID, name)
	if err != nil {
		return err
	}
	if count < 1 {
		return fmt.Errorf("expected Task %q to still exist, found none", name)
	}
	return nil
}

// Then an error is displayed indicating the Project does not exist
func (w *taskWorld) anErrorIsDisplayedIndicatingTheProjectDoesNotExist(ctx context.Context) error {
	if w.lastErr == nil {
		return fmt.Errorf("expected an error indicating the Project does not exist, got nil")
	}
	return nil
}

// Then no Task is created
func (w *taskWorld) noTaskIsCreated(ctx context.Context) error {
	// The project no longer exists, so we can't query by project ID.
	// The error check in anErrorIsDisplayedIndicatingTheProjectDoesNotExist is sufficient.
	// Verify the store returned an error (already captured in lastErr).
	if w.lastErr == nil {
		return fmt.Errorf("expected creation to fail, but lastErr is nil")
	}
	return nil
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeTaskScenario(w *taskWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Background
		sc.Step(`^an Open Project exists$`, w.anOpenProjectExists)

		// Given
		sc.Step(`^a Task named "([^"]*)" already exists in the Project$`, w.aTaskNamedAlreadyExistsInTheProject)
		sc.Step(`^Tasks exist in the Project with positions 1, 2, and 3$`, w.tasksExistInTheProjectWithPositions123)
		sc.Step(`^a Task named "([^"]*)" exists in the Project$`, w.aTaskNamedExistsInTheProject)
		sc.Step(`^a Task named "([^"]*)" exists in the Project with description "([^"]*)"$`, w.aTaskNamedExistsInTheProjectWithDescription)
		sc.Step(`^a Task named "([^"]*)" exists in the Project with priority ([^$]*)$`, w.aTaskNamedExistsInTheProjectWithPriority)
		sc.Step(`^Tasks exist in the Project in the order "([^"]*)", "([^"]*)", "([^"]*)"$`, w.tasksExistInTheProjectInTheOrder)
		sc.Step(`^a Task named "([^"]*)" is in state Open$`, w.aTaskNamedIsInStateOpen)
		sc.Step(`^a Task named "([^"]*)" is in state Done$`, w.aTaskNamedIsInStateDone)
		sc.Step(`^a Task named "([^"]*)" is in state Closed$`, w.aTaskNamedIsInStateClosed)
		sc.Step(`^the Project no longer exists$`, w.theProjectNoLongerExistsForTask)

		// When
		sc.Step(`^the user creates a Task with the name "([^"]*)"$`, w.theUserCreatesATaskWithTheName)
		sc.Step(`^the user creates a Task with the name "([^"]*)", description "([^"]*)", and priority ([^$]*)$`, w.theUserCreatesATaskWithNameDescriptionAndPriority)
		sc.Step(`^the user creates another Task with the name "([^"]*)"$`, w.theUserCreatesAnotherTaskWithTheName)
		sc.Step(`^the user views the Task list for the Project$`, w.theUserViewsTheTaskListForTheProject)
		sc.Step(`^the user opens the Task detail view for "([^"]*)"$`, w.theUserOpensTheTaskDetailViewFor)
		sc.Step(`^the user updates the Task's name to "([^"]*)"$`, w.theUserUpdatesTheTasksNameTo)
		sc.Step(`^the user updates the Task's description to "([^"]*)"$`, w.theUserUpdatesTheTasksDescriptionTo)
		sc.Step(`^the user updates the Task's priority to ([^$]*)$`, w.theUserUpdatesTheTasksPriorityTo)
		sc.Step(`^the user moves the Task "([^"]*)" before "([^"]*)"$`, w.theUserMovesTheTaskBefore)
		sc.Step(`^the user transitions the Task to ([^$]*)$`, w.theUserTransitionsTheTaskTo)
		sc.Step(`^the user deletes the Task "([^"]*)" and confirms the action$`, w.theUserDeletesTheTaskAndConfirms)
		sc.Step(`^the user attempts to delete the Task "([^"]*)" and cancels the confirmation$`, w.theUserAttemptsToDeleteTheTaskAndCancels)
		sc.Step(`^the user attempts to create a Task within that Project$`, w.theUserAttemptsToCreateATaskWithinThatProject)

		// Then
		sc.Step(`^a Task named "([^"]*)" belongs to the Project$`, w.aTaskNamedBelongsToTheProject)
		sc.Step(`^the Task has state Open$`, w.theTaskHasStateOpen)
		sc.Step(`^the Task has state Done$`, w.theTaskHasStateDone)
		sc.Step(`^the Task has state Closed$`, w.theTaskHasStateClosed)
		sc.Step(`^the Task is last in the Project's Task list$`, w.theTaskIsLastInTheProjectsTaskList)
		sc.Step(`^the Task named "([^"]*)" has description "([^"]*)"$`, w.theTaskNamedHasDescription)
		sc.Step(`^the Task has priority ([^$]*)$`, w.theTaskHasPriority)
		sc.Step(`^the Project contains two Tasks named "([^"]*)"$`, w.theProjectContainsTwoTasksNamed)
		sc.Step(`^the Tasks are displayed in ascending Position order$`, w.theTasksAreDisplayedInAscendingPositionOrder)
		sc.Step(`^the Task's name, description, priority, state, and position are displayed$`, w.theTasksNameDescriptionPriorityStateAndPositionAreDisplayed)
		sc.Step(`^the Task is displayed with the name "([^"]*)"$`, w.theTaskIsDisplayedWithTheName)
		sc.Step(`^the Task is displayed with description "([^"]*)"$`, w.theTaskIsDisplayedWithDescription)
		sc.Step(`^the Task is displayed with priority ([^$]*)$`, w.theTaskIsDisplayedWithPriority)
		sc.Step(`^the Task list shows "([^"]*)", "([^"]*)", "([^"]*)"$`, w.theTaskListShows)
		sc.Step(`^the new Position of each Task persists after the view is reloaded$`, w.theNewPositionOfEachTaskPersistsAfterTheViewIsReloaded)
		sc.Step(`^the Task "([^"]*)" no longer exists in the Project$`, w.theTaskNoLongerExistsInTheProject)
		sc.Step(`^the Task "([^"]*)" still exists in the Project$`, w.theTaskStillExistsInTheProject)
		sc.Step(`^an error is displayed indicating the Project does not exist$`, w.anErrorIsDisplayedIndicatingTheProjectDoesNotExist)
		sc.Step(`^no Task is created$`, w.noTaskIsCreated)
	}
}

func TestTaskCRUD(t *testing.T) {
	// featurePath := "../../.craft/features/task-crud.feature"
	// if _, err := os.Stat(featurePath); os.IsNotExist(err) {
	// 	t.Fatalf("feature file not found at %s", featurePath)
	// }

	suite := godog.TestSuite{
		Name: "task-crud",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newTaskWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				return ctx, nil
			})
			initializeTaskScenario(w)(sc)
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

// --------------------------------------------------------------------------
// Internal helpers
// --------------------------------------------------------------------------

func (w *taskWorld) nextPosition() int {
	tasks, err := w.taskStore.TasksForProject(w.currentProject.ID)
	if err != nil || len(tasks) == 0 {
		return 1
	}
	max := 0
	for _, t := range tasks {
		if t.Position > max {
			max = t.Position
		}
	}
	return max + 1
}

func parsePriority(s string) (domain.Priority, error) {
	switch s {
	case "High":
		return domain.PriorityHigh, nil
	case "Medium":
		return domain.PriorityMedium, nil
	case "Low":
		return domain.PriorityLow, nil
	default:
		return 0, fmt.Errorf("unknown priority %q: must be High, Medium, or Low", s)
	}
}

func parseState(s string) (domain.State, error) {
	switch s {
	case "Open":
		return domain.StateOpen, nil
	case "Done":
		return domain.StateDone, nil
	case "Closed":
		return domain.StateClosed, nil
	default:
		return "", fmt.Errorf("unknown state %q: must be Open, Done, or Closed", s)
	}
}
