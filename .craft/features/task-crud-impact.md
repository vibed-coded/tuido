# Impact Report: Task CRUD

Generated: 2026-04-05

## Summary
- Conflicts: 0
- Redundancies: 0
- Gaps found: 4
- Safe additions: 19

## Action required before proceeding

None. No conflicts were found.

## Redundancies (review before test-writer runs)

None. The existing tests that reference `CreateTask` and `TasksForProject` in
`internal/store/project_store_test.go` and `test/acceptance/project_crud_test.go`
use those methods only as test-world setup helpers to verify Project-scoped behaviour
(task state preservation on close/reopen, cascade delete on project delete).
They do not cover Task CRUD behaviour and should be kept as-is.

## Gaps (test-writer will address these)

GAP: `tasks` table schema has no `description` or `priority` columns. The existing
`store.Migrate` in `internal/store/project_store.go` defines `tasks` with only
`id`, `project_id`, `name`, `state`, and `position`. The new feature requires
`description TEXT` and `priority INTEGER` columns. The implementor must extend
the migration before any Task CRUD store tests can pass.

GAP: The existing `ProjectStore.CreateTask` has signature
`(projectID int64, name string, state domain.State)` — no description or priority.
This method is called from four locations in `project_store_test.go` and
`project_crud_test.go` as a seeding helper. The test-writer must introduce a new
dedicated Task store API (e.g. a `TaskStore` type or new methods on `ProjectStore`)
with the full creation signature `(projectID int64, name, description string,
priority domain.Priority, position int)` without changing the existing `CreateTask`
helper signature, which existing tests depend on.

GAP: No domain unit tests exist for `domain.Task` state transitions
(Open → Done, Open → Closed, Done → Closed, and all reverses). The existing
`project_test.go` constructs bare `domain.Task` struct literals — no Task
constructor or transition methods are exercised. The test-writer must add
`internal/domain/task_test.go` covering all six transition scenarios from the
feature plus Task construction.

GAP: No acceptance test file exists for Task CRUD. The existing
`test/acceptance/project_crud_test.go` is scoped to Project CRUD only. The
test-writer must create `test/acceptance/task_crud_test.go` wired to
`.craft/features/task-crud.feature`.

## Safe additions

NEW: "Creating a Task with a name appends it to the Project in Open state" — no existing coverage, safe to add.
NEW: "Creating a Task with an optional description and priority" — no existing coverage, safe to add.
NEW: "Creating a Task with no description or priority" — no existing coverage, safe to add.
NEW: "Two Tasks in the same Project may share the same name" — no existing coverage, safe to add.
NEW: "Viewing Tasks in a Project displays them in Position order" — no existing coverage, safe to add.
NEW: "Viewing the details of a single Task" — no existing coverage, safe to add.
NEW: "Updating a Task's name" — no existing coverage, safe to add.
NEW: "Updating a Task's description" — no existing coverage, safe to add.
NEW: "Updating a Task's priority" — no existing coverage, safe to add.
NEW: "Reordering Tasks persists the new Position" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Open to Done" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Open to Closed" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Done back to Open" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Closed back to Open" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Done to Closed" — no existing coverage, safe to add.
NEW: "Transitioning a Task from Closed to Done" — no existing coverage, safe to add.
NEW: "Deleting a Task after confirmation removes it permanently" — no existing coverage, safe to add.
NEW: "Cancelling Task deletion leaves the Task unchanged" — no existing coverage, safe to add.
NEW: "Creating a Task for a Project that no longer exists surfaces an error" — no existing coverage, safe to add.

PIPELINE: CLEAR — test-writer can proceed
