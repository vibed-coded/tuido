# Epic: Project and Task Management

## Why this matters
A developer working from the terminal needs to track work without leaving their environment. This epic establishes the core of tuido: projects that group related tasks, a live dashboard showing what is active, and full CRUD so nothing is stuck or lost. Without this foundation, nothing else in the application exists.

## Outcomes we want
- A user can create, update, and delete projects and tasks entirely from the TUI
- The active dashboard gives an immediate read of every open project: name, open/done task counts, and due date if set
- Closing a project or task preserves its history so work can be resumed later
- A historical dashboard shows closed projects, filtered from the same view

## Outcomes we do NOT want
- Soft-delete / recycle-bin behaviour — deleted records are gone permanently
- Closed tasks being counted in the active progress totals
- Task state being reset when a project is closed or reopened

## Who benefits
- Terminal-first developer: manages ongoing work without switching to a browser-based tool

## Ubiquitous language introduced
| Term | Brief definition |
|------|-----------------|
| Project | A named container that groups related Tasks; has an optional due date and a state |
| Task | A unit of work that belongs to exactly one Project |
| Open | The default active state for a Project or Task — work is in progress or not yet started |
| Done | A Project or Task that has been completed successfully |
| Closed | A Project or Task that has been abandoned or cancelled; not counted in active progress totals |
| Active Dashboard | The default landing view; shows only Open Projects with their open/done task counts |
| Historical Dashboard | A filtered view of the same dashboard showing Closed Projects |

## Features (added as sliced)
- [x] Project CRUD
- [x] Task CRUD
- [x] Active Dashboard
- [x] Historical Dashboard

---

# Epic 2: Runnable TUI

## Why this matters
The persistence layer and dashboard model exist but the app cannot be launched or used. This epic makes tuido real: a binary that opens, shows live data, and lets the developer add their first project and task without leaving the terminal.

## Outcomes we want
- `go run .` launches a live Bubble Tea TUI
- The Active Dashboard renders Open Projects from SQLite
- The user can quit with a keypress
- On first run with no data, the empty-state message is shown
- The user can navigate from the Active Dashboard into a Project Detail View
- The Project Detail View shows the project header, open/done task counts, optional due date, and the Task list with strikethrough on Done tasks
- The user can create a new Project from the dashboard
- The user can create a new Task inside a Project from the Project Detail View

## Outcomes we do NOT want
- Edit, delete, or close operations — deferred to a later epic
- Configuration files or complex setup
- Seed or demo data injected at startup

## Who benefits
- Terminal-first developer: can start tracking real work immediately after launching the app

## Ubiquitous language introduced
| Term | Brief definition |
|------|-----------------|

## Features (added as sliced)
- [x] Wire main.go
- [x] Create Project
- [x] Project Detail View
- [ ] Create Task
