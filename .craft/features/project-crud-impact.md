# Impact Report: Project CRUD

Generated: 2026-04-05

## Summary
- Conflicts: 0
- Redundancies: 0
- Gaps found: 0
- Safe additions: 14

## Action required before proceeding

None. No conflicts were found.

## Redundancies (review before test-writer runs)

None. No existing tests exist in this repository. This is a greenfield codebase
with no `*_test.go` files and no other `.feature` files.

## Gaps (test-writer will address these)

None introduced by this feature file. All scenarios map directly to acceptance
criteria documented in `.craft/features/project-crud.md`. The following
behaviours implied by sibling feature documents depend on the Project persistence
layer being established here, but they are out of scope for this slice and will
be addressed when those features are tested:

- Active Dashboard query consuming Open/Closed Project state (`.craft/features/active-dashboard.md`)
- Task cascade delete via Project FK (`.craft/features/task-crud.md`)

## Safe additions

NEW: Create a Project with a name only — no existing coverage, safe to add
NEW: Create a Project with an optional description — no existing coverage, safe to add
NEW: Create a Project with an optional due date — no existing coverage, safe to add
NEW: Two Projects may share the same name — no existing coverage, safe to add
NEW: View a list of all Projects — no existing coverage, safe to add
NEW: View the details of a single Project — no existing coverage, safe to add
NEW: Update a Project's name, description, and due date — no existing coverage, safe to add
NEW: Close an Open Project — no existing coverage, safe to add
NEW: Reopen a Closed Project — no existing coverage, safe to add
NEW: Task state is not changed when a Project is closed — no existing coverage, safe to add
NEW: Task state is not changed when a Project is reopened — no existing coverage, safe to add
NEW: Delete a Project after confirming the action — no existing coverage, safe to add
NEW: Deleting a Project permanently removes all of its Tasks — no existing coverage, safe to add
NEW: Cancelling the delete confirmation leaves the Project unchanged — no existing coverage, safe to add

PIPELINE: CLEAR — test-writer can proceed
