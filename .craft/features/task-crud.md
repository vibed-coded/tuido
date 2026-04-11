# Feature: Task CRUD

## Epic
Project and Task Management — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to create, view, update, and delete Tasks within a Project, so that I can track individual units of work and their progress.

## Acceptance criteria
- [ ] A user can create a Task within a Project with a required name, optional description, and optional priority
- [ ] A newly created Task has state Open and is appended to the end of the Project's Task list
- [ ] A user can view the list of Tasks for a Project in Position order
- [ ] A user can view the details of a single Task
- [ ] A user can update a Task's name, description, and priority
- [ ] A user can reorder Tasks within a Project; the new Position persists
- [ ] A user can transition a Task to Done, Closed, or back to Open
- [ ] A user can delete a Task after confirming the action
- [ ] Deleting a Task hard-deletes it permanently
- [ ] Two Tasks within the same Project may share the same name

## Scope — what this slice includes
- SQLite schema: tasks table (id auto-increment, project_id FK, name, description, priority numeric, position numeric, state)
- Domain model: Task struct with state transitions (Open ↔ Done, Open ↔ Closed, Done ↔ Closed) and Priority type
- Persistence layer: create, list-by-project, get-by-id, update, reorder, delete queries via database/sql
- TUI: forms/prompts for create and update; confirmation prompt before delete
- TUI: task list view (within project context) and task detail view
- TUI: reorder interaction within the task list

## Domain terms used
- Task: unit of work belonging to exactly one Project
- Project: parent container; Tasks are always accessed within a Project context
- Open: default active state for a Task
- Done: Task completed successfully
- Closed: Task abandoned/cancelled; not counted in active progress totals
- Priority: visual label (High/Medium/Low) stored as numeric; does not affect display order
- Position: user-controlled numeric value that determines display order within a Project

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|
| — | — | — |

## Notes

### Confirmed decisions
- Tasks are always accessed within a Project — no cross-project flat list in this slice
- Task ID is auto-increment integer
- Task names are not unique within a Project
- No due date on Tasks
- Priority values: High = 1, Medium = 2, Low = 3 (numeric backend); display is always High/Medium/Low
- Priority is a visual label only — does not drive display order in this slice
- Position drives display order; new Tasks are appended (highest position value)
- State transitions are fully reversible: Open ↔ Done, Open ↔ Closed, Done ↔ Closed
- Task state is NOT reset when parent Project is closed or reopened
- Delete requires explicit user confirmation before executing
- Delete is a hard-delete; no cascade (Tasks have no children in this epic)

### Known unknowns
- Reorder interaction model not specified — needs TUI design decision (drag, swap, move-up/down keys)
- Position gap strategy not defined — inserting between two Tasks may require renumbering; fractional positions (e.g. lexicographic or float) are an alternative

### Failure modes
- User deletes a Task and cancels confirmation — no change
- User attempts to create a Task for a Project that has been deleted — Project must exist; error to surface in TUI
- Reorder leaves a gap in Position sequence — acceptable as long as relative order is preserved
