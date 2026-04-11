# Feature: Active Dashboard

## Epic
Project and Task Management — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want a dashboard that shows all my Open Projects at a glance, so that I can immediately see where active work stands without navigating into each project.

## Acceptance criteria
- [ ] The Active Dashboard is the landing view when the application starts
- [ ] The Active Dashboard shows only Open Projects
- [ ] Each row displays: project name, open task count / (open + done) task count, and due date if set
- [ ] Projects are ordered by due date ascending
- [ ] Projects without a due date appear at the bottom, ordered by ID ascending
- [ ] Closed tasks are not counted in the task totals
- [ ] When there are no Open Projects, a call-to-action message prompts the user to create a project
- [ ] The dashboard is read-only; selecting a project does not navigate in this slice

## Scope — what this slice includes
- Persistence query: list Open Projects with aggregated open/done task counts, ordered by due date then ID
- Domain: read model for the dashboard row (name, open count, done count, due date, state)
- TUI: Bubble Tea model rendering the dashboard list view
- TUI: empty state view with call-to-action message

## Domain terms used
- Active Dashboard: default landing view showing only Open Projects
- Project: named container with optional due date and state
- Open: active state — shown on this dashboard; used to filter both Projects and Task counts
- Done: completed Task state — counted in the task total denominator
- Closed: abandoned state — Projects excluded from this view; Tasks excluded from counts

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|
| — | — | — |

## Notes

### Confirmed decisions
- Landing view: Active Dashboard is the first screen on application start
- Filter: only Projects with state Open are shown
- Task count display: open / (open + done); Closed Tasks excluded from both numerator and denominator
- Sort order: due date ascending (nulls last), then ID ascending for Projects without a due date
- Empty state: call-to-action message when no Open Projects exist (no blank screen)
- Read-only slice: navigation into a Project's Task list is a separate future slice
- TUI framework: Bubble Tea (github.com/charmbracelet/bubbletea)
- Dashboard query consumes the Project and Task persistence layer from Project CRUD and Task CRUD

### Known unknowns
- Due date display format not confirmed (e.g. 2026-01-15, Jan 15, relative "in 3 days") — needs decision for TUI layout
- Column widths and terminal resize behaviour not specified — Bubble Tea layout details to decide during implementation

### Failure modes
- No Open Projects exist — show call-to-action, not an empty list
- Project exists but has no Tasks — display "0 / 0" for task counts
