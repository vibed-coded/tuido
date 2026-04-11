# Feature: Wire main.go

## Epic
Epic 2: Runnable TUI — `.craft/epic.md`

## Stack
Language: Go 1.23.4
Test runner: go test
BDD framework: godog (github.com/cucumber/godog v0.15.1)
Test file convention: *_test.go

## Value
As a terminal-first developer, I want to launch tuido with `go run .`, so that I can verify the app works end-to-end against a real database.

## Acceptance criteria
- [x] `go run .` opens the Bubble Tea TUI without error
- [x] The Active Dashboard displays Open Projects loaded from SQLite
- [x] Pressing `ctrl+q` quits the TUI cleanly
- [x] On first run with no data, the empty-state message is shown
- [x] If the XDG data directory does not exist, the app creates it before opening the database

## Approved — 2026-04-09

## Scope — what this slice includes
- `main.go`: open SQLite at XDG data path, run `Migrate`, call `ListOpenWithTaskCounts`, start `tea.NewProgram`
- `DashboardModel.Update`: handle `q` keypress → return `tea.Quit`
- XDG data directory resolution and creation

## Domain terms used
- Active Dashboard
- Open (Project state)

## New terms proposed
| Term | Proposed definition | Status |
|------|---------------------|--------|

## Notes

### Confirmed decisions
- Database file: `$XDG_DATA_HOME/tuido/tuido.db` (defaults to `~/.local/share/tuido/tuido.db` when `$XDG_DATA_HOME` is unset)
- App creates the data directory if it does not exist
- Quit key: `q`
- `ctrl+c` also quits via Bubble Tea default behaviour

### Known unknowns
- None

### Failure modes
- DB open or migration failure: print error to stderr, exit non-zero; TUI is not started

## Deferred Scenarios

Noted by test-impact-reviewer. Not blocking — address in a follow-up feature
or add to the current feature's Gherkin before re-running.

- Wire-main acceptance tests must use a real (temp-dir) database on disk, not `:memory:` — the XDG path and directory-creation scenarios require a real file path to be meaningful.
- Acceptance tests should call an extracted `run(args []string, stdout, stderr io.Writer) int` function rather than shelling out to a compiled binary — keeps godog integration clean and avoids compile-time setup in tests.
- The `q` keypress → `tea.Quit` branch does not yet exist in `DashboardModel.Update`; a unit test for this path should be written before the acceptance test for "Pressing q quits the application cleanly".

## Review Feedback — 2026-04-07

### Feedback received
The application does not work. Pressing a key just writes it to the screen and the app cannot be exited. The developer expects ctrl+q to quit. There is no visible binding or update handler for H and A keys — these also probably need a ctrl prefix.

### Routed to
implementor

### Reason
The scenarios correctly describe key-driven quit and navigation behaviour. The implementation of key handling in DashboardModel.Update is missing or broken — raw key presses are falling through to the terminal instead of being handled by the Bubble Tea model.
