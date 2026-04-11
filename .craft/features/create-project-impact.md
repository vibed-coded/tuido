# Impact Report: Create Project

Generated: 2026-04-09

## Summary
- Conflicts: 0
- Redundancies: 1
- Gaps found: 4
- Safe additions: 4

`PIPELINE: CLEAR — test-writer can proceed`

---

## Action required before proceeding

None. No conflicts were found.

---

## Redundancies (review before test-writer runs)

REDUNDANT: `test/acceptance/active_dashboard_test.go` (step `theActiveDashboardIsShown`, registered at line 473) already covers the assertion `the Active Dashboard is shown`. The step definition is reusable, not a duplicate scenario — the test-writer must register the same step regex in the new create-project acceptance suite rather than rewriting it.

Note: `test/acceptance/project_crud_test.go` has step definitions for `a Project named "..." exists` (Given) and assertion variants. The new scenario "New Project appears on the Active Dashboard after save" uses `a Project named "API Refactor" is listed on the Active Dashboard` — phrased differently and is a TUI-level check, not a store-level check, so not redundant. The test-writer should avoid duplicating the store-level check.

---

## Gaps found

GAP: `ctrl+p` on `DashboardModel` opening the Create Project form has no existing coverage. `dashboard_model.go` handles `KeyCtrlQ` but has no branch for `KeyCtrlP`. No unit test in `dashboard_model_test.go` and no acceptance step in any existing test file covers this keypress.

GAP: The Create Project form itself (name, description, due date fields; tab navigation; required name validation; due date format validation) has no corresponding model, unit tests, or acceptance steps anywhere in the existing suite. No `*form*` or `*Form*` Go source file exists under `internal/tui/`.

GAP: The escape-to-cancel behaviour on the Create Project form (discard input, return to Active Dashboard) has no existing coverage.

GAP: "No new Project has been saved" assertion (used in the empty-name and invalid-date scenarios) has no existing step definition or store-level helper in any acceptance test file.

---

## Safe additions

All 7 scenarios are safe to add — no existing TUI-level coverage of any create-project flow.

---

## Key files the test-writer will need

- `internal/tui/dashboard_model.go` — must gain a `KeyCtrlP` branch in `Update` that transitions to a new form model
- `internal/tui/dashboard_model_test.go` — unit tests for `ctrl+p` transition
- `test/acceptance/active_dashboard_test.go` — existing `theActiveDashboardIsShown` step can be reused; the new suite should share or import it
- `test/acceptance/project_crud_test.go` — `newProjectWorld` / `store.ProjectStore` helpers available for seeding
- `features/create-project.feature` — the Gherkin source
