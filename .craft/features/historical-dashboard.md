# Feature: Historical Dashboard

## Epic
Project and Task Management — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want a dashboard that shows all my Closed Projects, so that I can review abandoned or cancelled work without it cluttering the Active Dashboard.

## Acceptance criteria
- [ ] Pressing `H` on the Active Dashboard navigates to the Historical Dashboard
- [ ] Pressing `A` on the Historical Dashboard navigates back to the Active Dashboard
- [ ] The Historical Dashboard shows only Closed Projects
- [ ] Each row displays: project name, open task count / (open + done) task count, and due date if set
- [ ] Closed Tasks are not counted in the task totals
- [ ] Projects are ordered by name ascending
- [ ] When there are no Closed Projects, an empty-state message is shown
- [ ] The Historical Dashboard is read-only; no actions are available in this slice

## Scope — what this slice includes
- Persistence query: list Closed Projects with aggregated open/done task counts, ordered by name ascending
- Domain: reuse the existing dashboard row read model (name, open count, done count, due date, state)
- TUI: Bubble Tea model for the Historical Dashboard view, reusing column layout from the Active Dashboard
- TUI: `H` keypress handler on Active Dashboard to switch to Historical Dashboard
- TUI: `A` keypress handler on Historical Dashboard to switch back to Active Dashboard
- TUI: empty-state message when no Closed Projects exist

## Domain terms used
- Historical Dashboard: filtered variant of the Active Dashboard showing only Closed Projects
- Closed: abandoned/cancelled state — the filter criterion for this view
- Open: Task state counted in the numerator of task totals
- Done: Task state counted in the denominator of task totals
- Active Dashboard: the view navigated to via `A`

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|
| — | — | — |

## Notes

### Confirmed decisions
- Navigation architecture: a parent `AppModel` owns the active screen and handles navigation messages. `DashboardModel.Update` and `HistoricalDashboardModel.Update` emit a `tea.Cmd` (navigation message) when `H` or `A` is pressed respectively; `AppModel.Update` switches the active model. Neither dashboard model returns the other model type directly.
- Filter: only Projects with state Closed are shown
- Task count display: open / (open + done); Closed Tasks excluded from both numerator and denominator — same logic as Active Dashboard
- Sort order: name ascending (case-insensitive ordering not specified; default database collation is acceptable)
- Navigation: `H` on Active Dashboard → Historical Dashboard; `A` on Historical Dashboard → Active Dashboard
- Read-only slice: no reopen or delete actions from this view
- Empty state: show a message when no Closed Projects exist; no call-to-action (user cannot close a project from here)
- Column layout mirrors the Active Dashboard

### Known unknowns
- Case sensitivity of name sort not confirmed — default SQLite collation (case-insensitive for ASCII) assumed acceptable
- Due date display format inherits the same open question as Active Dashboard (not yet decided)

### Failure modes
- No Closed Projects exist — show empty-state message, not a blank screen
- Project exists but has no Tasks — display "0 / 0" for task counts
