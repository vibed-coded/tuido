# Impact Report: Historical Dashboard

Generated: 2026-04-06

---

## Summary

- Conflicts: 1
- Redundancies: 3
- Gaps found: 3
- Safe additions: 6

---

## PIPELINE: CLEAR — test-writer can proceed

---

## Conflict (resolved)

**`internal/tui/dashboard_model.go:32-48` and `test/acceptance/active_dashboard_test.go:280-290` — navigation assumption conflict.**

**Resolution:** Parent `AppModel` architecture chosen (Option B). `DashboardModel.Update` emits a navigation `tea.Cmd`; `AppModel` handles the screen switch. `DashboardModel.Update` never returns a `HistoricalDashboardModel` directly. The scope of `TestDashboardModel_Update_SelectDoesNotNavigateAwayFromDashboard` should be narrowed to `Enter` only — the `H` key is explicitly out of scope for that test.

---

## Redundancies (review before test-writer runs)

**REDUNDANT (partial): `internal/store/dashboard_store_test.go` — `TestListOpenWithTaskCounts_ClosedTasksExcludedFromCounts`** already covers the task-count exclusion logic. The historical equivalent needs a new method (e.g., `ListClosedWithTaskCounts`). Test-writer should write a new store test against the new query method without duplicating the rule description.

**REDUNDANT (partial): `internal/tui/dashboard_model_test.go` — due-date display tests** already verify due-date rendering. If `HistoricalDashboardModel` reuses the same rendering code, test-writer should check for a shared helper rather than writing structural copies.

**REDUNDANT (partial): `test/acceptance/active_dashboard_test.go` — `onlyTheOpenProjectAppearsInTheDashboard`** is a structural mirror of the new "Historical Dashboard shows only Closed Projects" scenario. No deletion warranted — behaviour is different. Test-writer should reuse the seeding helpers.

---

## Gaps (test-writer will address)

- `ListClosedWithTaskCounts` (or equivalent) store method has no existing coverage.
- Navigation key handling (`H` on Active Dashboard, `A` on Historical Dashboard) has no existing coverage.
- `HistoricalDashboardModel` does not exist — test-writer drives its design from scratch.

---

## Safe additions

- "Historical Dashboard shows only Closed Projects" — no existing coverage for the store query returning only Closed Projects.
- "Each row displays project name, task counts, and due date" (Historical Dashboard) — no existing `HistoricalDashboardModel.View` coverage.
- "Row for a project with no due date omits the due date" (Historical Dashboard) — no existing coverage.
- "Projects are ordered by name ascending" — name ordering not tested anywhere in the existing suite.
- "Empty-state message is shown when there are no Closed Projects" — distinct from Active Dashboard empty state.
- "Historical Dashboard offers no actions" — no read-only enforcement test for Historical Dashboard.
