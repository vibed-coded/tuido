# Feature: Project CRUD

## Epic
Project and Task Management — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to create, view, update, and delete projects, so that I can organise my work into named containers without leaving the terminal.

## Acceptance criteria
- [ ] A user can create a Project with a required name, optional description, and optional due date
- [ ] A newly created Project has state Open
- [ ] A user can view a list of all Projects
- [ ] A user can view the details of a single Project
- [ ] A user can update a Project's name, description, and due date
- [ ] A user can close an Open Project (state transitions to Closed)
- [ ] A user can reopen a Closed Project (state transitions to Open)
- [ ] A user can delete a Project after confirming the action
- [ ] Deleting a Project hard-deletes it and all of its Tasks permanently
- [ ] Two Projects may share the same name

## Scope — what this slice includes
- SQLite schema: projects table (id auto-increment, name, description, due_date, state)
- Domain model: Project struct with state transitions (Open ↔ Closed)
- Persistence layer: create, list, get-by-id, update, delete queries via database/sql
- TUI: forms/prompts for create and update; confirmation prompt before delete
- TUI: project list view and project detail view

## Domain terms used
- Project: named container grouping Tasks; has optional due date and state
- Open: default active state
- Closed: abandoned/cancelled state; reversible
- Task: referenced for cascade delete behaviour only in this slice

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|
| — | — | — |

## Notes

### Confirmed decisions
- SQLite via `modernc.org/sqlite` (pure Go, no CGO) with raw `database/sql` — no ORM or query builder
- Project ID is auto-increment integer
- Project names are not unique
- Description is optional; no length constraint defined yet
- Due date is optional; no validation of past dates defined yet
- Delete requires explicit user confirmation in the TUI before executing
- Delete is a cascade hard-delete: all Tasks belonging to the Project are permanently removed
- State transitions: Open → Closed (close), Closed → Open (reopen); both are reversible
- Task state is NOT reset when a Project is closed or reopened (enforced by epic non-goal)

### Known unknowns
- Due date format/type not confirmed (string, time.Time, nullable column) — needs decision before schema migration
- No constraint on description length; may need to revisit for TUI layout

### Failure modes
- User attempts to delete a Project and cancels the confirmation — no change to state
- Duplicate name on create — allowed; no error
- Database unavailable on startup — needs error surface path (outside this slice)
