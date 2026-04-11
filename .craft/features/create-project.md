# Feature: Create Project

## Epic
Epic 2: Runnable TUI — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to create a new Project from the Active Dashboard, so that I can start organising work without leaving the terminal.

## Acceptance criteria
- [x] Pressing `ctrl+p` on the Active Dashboard opens the Create Project form
- [x] The form has three fields: name (required), description (optional), due date (optional)
- [x] Pressing `tab` moves focus to the next field
- [x] Pressing `enter` saves the Project and returns to the Active Dashboard
- [x] The newly created Project appears in the Active Dashboard immediately after save
- [x] Pressing `escape` cancels the form and returns to the Active Dashboard with no changes
- [x] Submitting with an empty name does not save and keeps the form open

## Scope — what this slice includes
- TUI: Create Project form with name, description, and due date fields
- TUI: `ctrl+p` keypress on `DashboardModel` opens the form
- TUI: `enter` calls `CreateProject` and transitions back to the Active Dashboard
- TUI: `escape` discards input and transitions back to the Active Dashboard
- No changes to the persistence layer — `CreateProject` already exists

## Domain terms used
- Project
- Open
- Active Dashboard

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|

## Notes

### Confirmed decisions
- Trigger key: `ctrl+p` from the Active Dashboard
- Submit: `enter`
- Cancel: `escape`
- Tab navigates between fields
- Name is required — empty name submission is a no-op, form stays open
- Description and due date are optional
- After save, the app returns to the Active Dashboard and the new Project is visible
- Persistence layer (`CreateProject`) already exists from Epic 1 — no schema or query changes needed

### Confirmed decisions (continued)
- Due date input: free-text field with `YYYY-MM-DD` placeholder; validated before save
- Due date storage: Unix timestamp (integer) in SQLite — not a datetime string
- Invalid date format on submit — form stays open, no save

### Failure modes
- Empty name on submit — form stays open, no save
- User presses escape mid-entry — input is discarded, no save
