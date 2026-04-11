# Feature: Create Task

## Epic
Epic 2: Runnable TUI — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to create a new Task inside a Project from the Project Detail View, so that I can track units of work without leaving the terminal.

## Acceptance criteria
- [ ] Pressing `ctrl+c` on the Project Detail View opens the Create Task form
- [ ] The form has three fields: name (required), description (optional), priority (optional)
- [ ] Vim bindings (`j`/`k`) move focus between fields
- [ ] Pressing `enter` saves the Task and returns to the Project Detail View
- [ ] The newly created Task appears at the bottom of the Task list immediately after save
- [ ] Pressing `escape` cancels the form and returns to the Project Detail View with no changes
- [ ] Submitting with an empty name does not save and keeps the form open
- [ ] The new Task has state Open and is appended at the end of the Project's Task list

## Scope — what this slice includes
- TUI: Create Task form with name, description, and priority fields
- TUI: `ctrl+c` keypress on the Project Detail View opens the form
- TUI: `enter` calls `CreateTask` and transitions back to the Project Detail View
- TUI: `escape` discards input and transitions back to the Project Detail View
- No changes to the persistence layer — `CreateTask` already exists

## Domain terms used
- Task
- Project
- Open
- Priority
- Position

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|

## Notes

### Confirmed decisions
- Trigger key: `ctrl+c` from the Project Detail View
- Submit: `enter`
- Cancel: `escape`
- Field navigation: vim bindings (`j` down, `k` up) — to be made configurable in a future slice
- Fields: name (required), description (optional), priority (optional — High/Medium/Low)
- Name is required — empty name submission is a no-op, form stays open
- New Task state is Open
- New Task is appended at the end of the Project's Task list (highest Position)
- Persistence layer (`CreateTask`) already exists from Epic 1 — no schema or query changes needed

### Blockers
- **Project Detail View** must exist before this slice can be implemented — there is no TUI surface to trigger `ctrl+c` from. Slice it before running the pipeline for Create Task.

### Confirmed decisions (continued)
- Priority input: select list showing High / Medium / Low; Up/Down arrow keys move selection; defaults to no selection (optional field)

### Failure modes
- Empty name on submit — form stays open, no save
- User presses escape mid-entry — input is discarded, no save
