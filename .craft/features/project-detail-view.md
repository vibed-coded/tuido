# Feature: Project Detail View

## Epic
Epic 2: Runnable TUI — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to open a Project and see its Tasks, so that I can review and act on the work inside it without leaving the terminal.

## Acceptance criteria
- [x] Pressing `enter` on a focused Project in the Active Dashboard opens the Project Detail View
- [x] The view shows the project name as a header
- [x] The view shows a summary row with open/done task counts and the optional due date
- [x] The view shows the Task list in Position order
- [x] Done Tasks are rendered with strikethrough
- [x] Task list focus can be moved with the Up and Down arrow keys
- [x] Pressing `ctrl+a` returns the user to the Active Dashboard
- [x] Opening a Project with no Tasks shows an empty-state message

## Scope — what this slice includes
- TUI: `ProjectDetailModel` — new Bubble Tea model for the Project Detail View
- TUI: `enter` keypress on a focused row in `DashboardModel` transitions to `ProjectDetailModel`
- TUI: `ctrl+a` keypress in any view returns to the Active Dashboard
- TUI: task list rendering with strikethrough for Done Tasks
- No changes to the persistence layer — `ListTasksByProject` already exists

## Domain terms used
- Project
- Task
- Open
- Done
- Position
- Active Dashboard

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|

## Notes

### Confirmed decisions
- Navigation into view: `enter` on a focused Project row in the Active Dashboard; row focus is moved with arrow keys (existing behaviour)
- Navigation back: `ctrl+a` — works globally from any view
- Task list navigation: Up/Down arrow keys
- Layout: project name header → summary row (open/done counts + optional due date) → task list
- Done Tasks rendered with strikethrough; Open Tasks rendered normally
- Tasks displayed in Position order
- Empty-state message shown when a Project has no Tasks
- Persistence layer (`ListTasksByProject`) already exists from Epic 1 — no schema or query changes needed

### Known unknowns
- None

### Failure modes
- Project has no Tasks — empty-state message shown, no error
- User navigates back before any action — Active Dashboard state is unchanged
