# Impact Report: Project Detail View

Generated: 2026-04-09 (re-run after conflict resolution)

## Summary

- Conflicts: 0
- Redundancies: 1 (wiring awareness only — no action needed)
- Gaps found: 2
- Safe additions: 7

`PIPELINE: CLEAR — test-writer can proceed`

---

## Redundancies

REDUNDANT (wiring only): `ctrl+a` step text already registered in `test/acceptance/historical_dashboard_test.go`. The test-writer should follow the same per-world pattern — register steps on the new `projectDetailWorld`'s `ScenarioContext` independently. No deletion needed.

---

## Gaps

GAP: No acceptance test file exists for Project Detail View. All 8 scenarios need wiring in a new `test/acceptance/project_detail_view_test.go`.

GAP: `ProjectDetailModel` does not exist in `internal/tui/`. The test-writer must stub it with unit tests covering: header/summary rendering, Position-ordered task list, Done Task strikethrough, `j`/`k` key handling, `ctrl+a` key handling, and empty-state rendering.

---

## Safe additions

All 8 scenarios are safe to add. Notable first: `enter` on `DashboardModel` navigating to `ProjectDetailModel` — no existing coverage.

---

## Key files

- `internal/tui/dashboard_model.go` — `KeyEnter` branch must transition to `ProjectDetailModel`
- `internal/tui/project_detail_model.go` — new file (stub + implementation)
- `internal/tui/project_detail_model_test.go` — new unit test file
- `test/acceptance/project_detail_view_test.go` — new acceptance test file
- `features/project-detail-view.feature` — Gherkin source
