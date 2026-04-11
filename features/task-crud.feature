# Feature: Task CRUD
# Epic: Project and Task Management
# Stack: Go 1.23.4 / go test / godog (github.com/cucumber/godog v0.15.1)
# Generated from: .craft/features/task-crud.md

@project-and-task-management
Feature: Task CRUD

  As a terminal-first developer, I want to create, view, update, and delete Tasks within a Project,
  so that I can track individual units of work and their progress.

  Background:
    Given an Open Project exists

  @smoke @wip
  Scenario: Creating a Task with a name appends it to the Project in Open state
    When the user creates a Task with the name "Write unit tests"
    Then a Task named "Write unit tests" belongs to the Project
    And the Task has state Open
    And the Task is last in the Project's Task list

  @wip
  Scenario: Creating a Task with an optional description and priority
    When the user creates a Task with the name "Refactor handler", description "Simplify error paths", and priority High
    Then the Task named "Refactor handler" has description "Simplify error paths"
    And the Task has priority High

  @wip
  Scenario: Creating a Task with no description or priority
    When the user creates a Task with the name "Quick fix"
    Then the Task named "Quick fix" belongs to the Project
    And the Task has state Open

  @wip
  Scenario: Two Tasks in the same Project may share the same name
    Given a Task named "Write tests" already exists in the Project
    When the user creates another Task with the name "Write tests"
    Then the Project contains two Tasks named "Write tests"

  @wip
  Scenario: Viewing Tasks in a Project displays them in Position order
    Given Tasks exist in the Project with positions 1, 2, and 3
    When the user views the Task list for the Project
    Then the Tasks are displayed in ascending Position order

  @wip
  Scenario: Viewing the details of a single Task
    Given a Task named "Deploy to staging" exists in the Project
    When the user opens the Task detail view for "Deploy to staging"
    Then the Task's name, description, priority, state, and position are displayed

  @wip
  Scenario: Updating a Task's name
    Given a Task named "Old name" exists in the Project
    When the user updates the Task's name to "New name"
    Then the Task is displayed with the name "New name"

  @wip
  Scenario: Updating a Task's description
    Given a Task named "Refactor handler" exists in the Project with description "Old description"
    When the user updates the Task's description to "New description"
    Then the Task is displayed with description "New description"

  @wip
  Scenario: Updating a Task's priority
    Given a Task named "Fix bug" exists in the Project with priority Low
    When the user updates the Task's priority to High
    Then the Task is displayed with priority High

  @wip
  Scenario: Reordering Tasks persists the new Position
    Given Tasks exist in the Project in the order "Alpha", "Beta", "Gamma"
    When the user moves the Task "Gamma" before "Alpha"
    Then the Task list shows "Gamma", "Alpha", "Beta"
    And the new Position of each Task persists after the view is reloaded

  @wip
  Scenario: Transitioning a Task from Open to Done
    Given a Task named "Write tests" is in state Open
    When the user transitions the Task to Done
    Then the Task has state Done

  @wip
  Scenario: Transitioning a Task from Open to Closed
    Given a Task named "Write tests" is in state Open
    When the user transitions the Task to Closed
    Then the Task has state Closed

  @wip
  Scenario: Transitioning a Task from Done back to Open
    Given a Task named "Write tests" is in state Done
    When the user transitions the Task to Open
    Then the Task has state Open

  @wip
  Scenario: Transitioning a Task from Closed back to Open
    Given a Task named "Write tests" is in state Closed
    When the user transitions the Task to Open
    Then the Task has state Open

  @wip
  Scenario: Transitioning a Task from Done to Closed
    Given a Task named "Write tests" is in state Done
    When the user transitions the Task to Closed
    Then the Task has state Closed

  @wip
  Scenario: Transitioning a Task from Closed to Done
    Given a Task named "Write tests" is in state Closed
    When the user transitions the Task to Done
    Then the Task has state Done

  @wip
  Scenario: Deleting a Task after confirmation removes it permanently
    Given a Task named "Obsolete task" exists in the Project
    When the user deletes the Task "Obsolete task" and confirms the action
    Then the Task "Obsolete task" no longer exists in the Project

  @wip
  Scenario: Cancelling Task deletion leaves the Task unchanged
    Given a Task named "Important task" exists in the Project
    When the user attempts to delete the Task "Important task" and cancels the confirmation
    Then the Task "Important task" still exists in the Project

  @wip
  Scenario: Creating a Task for a Project that no longer exists surfaces an error
    Given the Project no longer exists
    When the user attempts to create a Task within that Project
    Then an error is displayed indicating the Project does not exist
    And no Task is created
