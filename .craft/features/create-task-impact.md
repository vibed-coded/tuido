# Impact Report: Create Task

Generated: 2026-04-09

## Summary
- Conflicts: 0
- Redundancies: 1 (partial — different layer, no action needed)
- Gaps found: 5
- Safe additions: 6

`PIPELINE: CLEAR — test-writer can proceed`

---

## Redundancies

REDUNDANT (partial): `features/task-crud.feature` already covers the store-layer assertions for "task in Open state, appended at end". The create-task scenario adds the TUI layer on top — both should be kept. No deletion needed.

---

## Gaps

GAP 1: `ProjectDetailModel` has no `ctrl+c` handler — no existing unit or acceptance coverage.

GAP 2: No `CreateTaskFormModel` exists in `internal/tui/` — needs a stub.

GAP 3: No `IsShowingCreateTaskForm()` introspection on `AppModel`.

GAP 4: `j`/`k` form field navigation has no test precedent — `CreateProjectFormModel` uses `tab`; `ProjectDetailModel` uses arrow keys for list nav.

GAP 5: Priority select list (High/Medium/Low, Up/Down arrow) has no test precedent in any existing form model.

---

## Key files for the test-writer

- `internal/tui/project_detail_model.go` — needs `ctrl+c` → form transition
- `internal/tui/create_project_form_model.go` — structural reference for new `CreateTaskFormModel`
- `test/acceptance/create_project_test.go` — closest acceptance test pattern
- `test/acceptance/project_detail_view_test.go` — world type and `AppModel` wiring to reuse
- `test/acceptance/task_crud_test.go` — store-layer helpers (`nextPosition`, `parsePriority`)
