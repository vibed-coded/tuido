# Impact Report: Active Dashboard

Generated: 2026-04-05

## Summary
- Conflicts: 0
- Redundancies: 0
- Gaps found: 2
- Safe additions: 10

## Action required before proceeding

None. No conflicts were found.

## Redundancies (review before test-writer runs)

None.

## Gaps (test-writer will address these)

GAP: Aggregated task counts (open count, open+done count) per Open Project have no
existing store-layer coverage. The existing `ProjectStore.List` and `TasksForProject`
methods are tested in isolation, but no test exercises a single query that joins
projects to their tasks and returns per-project counts filtered by state. The
test-writer will need a new store method (e.g. `ListOpenWithTaskCounts`) and
corresponding unit/acceptance tests.
Relevant existing files:
  - internal/store/project_store_test.go
  - test/acceptance/project_crud_test.go

GAP: The empty-state store path (no Open Projects exist) is covered at the store
layer by `TestProjectStore_List_ReturnsEmptySliceWhenNoProjectsExist` in
`internal/store/project_store_test.go`, but the corresponding TUI empty-state
rendering (call-to-action message) has no test at any layer. The test-writer must
add an acceptance-level test for the "Empty state call-to-action" scenario that
exercises the Bubble Tea model output, not just the store return value.

## Safe additions

NEW: "Active Dashboard displays Open Projects with task counts and due date" —
introduces the DashboardRow read model and the aggregating store query. No
existing test covers this shape of data. Safe to add.

NEW: "Active Dashboard is the landing view on application start" — application
startup and first-view routing are untested at every layer. Safe to add.

NEW: "Closed Projects are excluded from the Active Dashboard" — note: the existing
`TestProjectStore_List_ReturnsAllProjects` asserts that `List()` returns ALL
projects including Closed ones. This is intentional and must not change. The new
scenario requires a separate query/view method; it does not contradict the
existing test. Safe to add.

NEW: "Projects with a due date are ordered before Projects without one" — safe to add.

NEW: "Open Projects with due dates are ordered by due date ascending" — safe to add.

NEW: "Open Projects without a due date are ordered by ID ascending" — safe to add.

NEW: "Closed Tasks are excluded from task count totals" — no existing test covers
exclusion of Closed Tasks from an aggregate count. Safe to add.

NEW: "Project with no Tasks shows zero task counts" — no existing test covers
zero-task aggregate counts. Safe to add.

NEW: "Empty state call-to-action is shown when no Open Projects exist" — safe to add.

NEW: "Active Dashboard does not navigate into a Project when selected" — TUI
interaction is untested at every layer. Safe to add.

## Notes for test-writer

1. New acceptance test file: `test/acceptance/active_dashboard_test.go` — follow
   the per-scenario fresh world pattern from `project_crud_test.go` and `task_crud_test.go`.

2. A new store method is required (e.g. `ListOpenWithTaskCounts`) — additive, must
   not modify `ProjectStore.List()`.

3. The Bubble Tea model for the Active Dashboard is new code; add a unit test file
   alongside it (e.g. `internal/tui/dashboard_model_test.go`) to drive rendering logic.

4. `store.ProjectStore.List()` must not be modified — the dashboard query is a
   separate additive method.

PIPELINE: CLEAR — test-writer can proceed
