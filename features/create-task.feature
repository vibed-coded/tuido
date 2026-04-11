# Feature: Create Task
# Epic: Epic 2 — Runnable TUI
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/create-task.md

@runnable-tui
Feature: Create Task

  As a terminal-first developer, I want to create a new Task inside a Project from the Project Detail View,
  so that I can track units of work without leaving the terminal.

  Background:
    Given the Project Detail View is open

  @smoke @wip
  Scenario: New Task appears at the bottom of the Task list after save
    Given the Create Task form is open
    And the name field contains "Write integration tests"
    When the developer submits the form
    Then the Project Detail View is shown
    And a Task named "Write integration tests" is listed at the bottom of the Task list
    And the Task named "Write integration tests" has state Open

  @wip
  Scenario: ctrl+c opens the Create Task form
    When the developer presses ctrl+c
    Then the Create Task form is open

  @wip
  Scenario: Create Task form exposes name, description, and priority fields
    When the developer presses ctrl+c
    Then the Create Task form has a required name field
    And the Create Task form has an optional description field
    And the Create Task form has an optional priority field

  @wip
  Scenario: j moves focus to the next field
    Given the Create Task form is open
    And focus is on the name field
    When the developer presses j
    Then focus moves to the description field

  @wip
  Scenario: k moves focus to the previous field
    Given the Create Task form is open
    And focus is on the description field
    When the developer presses k
    Then focus moves to the name field

  @wip
  Scenario: Escape cancels the form and discards input
    Given the Create Task form is open
    And the name field contains "Abandoned Task"
    When the developer presses escape
    Then the Project Detail View is shown
    And no Task named "Abandoned Task" has been saved

  @wip
  Scenario: Submitting with an empty name keeps the form open
    Given the Create Task form is open
    And the name field is empty
    When the developer submits the form
    Then the Create Task form is still open
    And no new Task has been saved
