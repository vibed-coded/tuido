# Ubiquitous Language

> Single source of truth for domain vocabulary.
> All Gherkin scenarios, test names, and implementation code must use
> these terms exactly as defined here.
> Updated during epic and feature conversations.

---

## How to Add an Entry

**[Term]**
Definition: What this concept means in the domain. Be precise. Note what it is NOT.
Code mapping: Class, function, event, or module name this maps to.
Synonyms to avoid: Terms that mean something similar but must not be used.
Introduced: Epic N — [epic name]

---

## Terms

**Project**
Definition: A named container that groups related Tasks. Has an optional due date and a state (Open, Closed). Not a synonym for "workspace" or "board."
Code mapping: `Project` struct / model
Synonyms to avoid: workspace, board, folder
Introduced: Epic 1 — Project and Task Management

**Task**
Definition: A unit of work that belongs to exactly one Project. Has a state (Open, Done, Closed). Cannot exist outside a Project.
Code mapping: `Task` struct / model
Synonyms to avoid: item, todo, ticket
Introduced: Epic 1 — Project and Task Management

**Open**
Definition: The default active state for a Project or Task. Work is in progress or not yet started. Not the same as "active" (which is informal).
Code mapping: `StateOpen` constant
Synonyms to avoid: active, in-progress, pending
Introduced: Epic 1 — Project and Task Management

**Done**
Definition: A Project or Task that has been completed successfully. Distinct from Closed — it means the work was finished, not abandoned.
Code mapping: `StateDone` constant
Synonyms to avoid: complete, finished, resolved
Introduced: Epic 1 — Project and Task Management

**Closed**
Definition: A Project or Task that has been abandoned or cancelled without completion. Not counted in active progress totals. State is preserved so work can be resumed by reopening.
Code mapping: `StateClosed` constant
Synonyms to avoid: archived, cancelled, deleted
Introduced: Epic 1 — Project and Task Management

**Active Dashboard**
Definition: The default landing view of the TUI. Shows only Open Projects with their open/done task counts and optional due date.
Code mapping: `ActiveDashboard` view / component
Synonyms to avoid: home screen, main view
Introduced: Epic 1 — Project and Task Management

**Historical Dashboard**
Definition: A filtered variant of the Active Dashboard showing only Closed Projects. Accessed from the same dashboard with a filter toggle.
Code mapping: `HistoricalDashboard` view / component
Synonyms to avoid: archive view, closed projects list
Introduced: Epic 1 — Project and Task Management

**Priority**
Definition: A visual label on a Task indicating relative importance. Values: High, Medium, Low. Stored as a numeric value internally. Not used for automatic sorting — display order is always determined by the user's manual Position.
Code mapping: `Priority` type / constants `PriorityHigh`, `PriorityMedium`, `PriorityLow`
Synonyms to avoid: urgency, severity, rank
Introduced: Epic 1 — Feature: Task CRUD

**Position**
Definition: A user-controlled numeric ordering value on a Task within a Project. Determines display order. Independent of Priority. Persists across sessions.
Code mapping: `position` field on `Task` struct
Synonyms to avoid: order, index, sort order
Introduced: Epic 1 — Feature: Task CRUD
