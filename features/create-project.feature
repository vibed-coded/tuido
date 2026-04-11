# Feature: Create Project
# Epic: Epic 2 — Runnable TUI
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/create-project.md

@runnable-tui
Feature: Create Project

  As a terminal-first developer, I want to create a new Project from the Active Dashboard,
  so that I can start organising work without leaving the terminal.

  Background:
    Given the Active Dashboard is open

  @smoke @wip
  Scenario: New Project appears on the Active Dashboard after save
    Given the Create Project form is open
    And the name field contains "API Refactor"
    When the developer submits the form
    Then the Active Dashboard is shown
    And a Project named "API Refactor" is listed on the Active Dashboard

  @wip
  Scenario: ctrl+p opens the Create Project form
    When the developer presses ctrl+p
    Then the Create Project form is open

  @wip
  Scenario: Create Project form exposes name, description, and due date fields
    When the developer presses ctrl+p
    Then the Create Project form has a required name field
    And the Create Project form has an optional description field
    And the Create Project form has an optional due date field

  @wip
  Scenario: Tab moves focus to the next field
    Given the Create Project form is open
    And focus is on the name field
    When the developer presses tab
    Then focus moves to the description field

  @wip
  Scenario: Escape cancels the form and discards input
    Given the Create Project form is open
    And the name field contains "Abandoned Project"
    When the developer presses escape
    Then the Active Dashboard is shown
    And no Project named "Abandoned Project" is listed on the Active Dashboard

  @wip
  Scenario: Submitting with an empty name keeps the form open
    Given the Create Project form is open
    And the name field is empty
    When the developer submits the form
    Then the Create Project form is still open
    And no new Project has been saved

  @wip
  Scenario: Submitting with an invalid due date keeps the form open
    Given the Create Project form is open
    And the name field contains "Launch Plan"
    And the due date field contains "not-a-date"
    When the developer submits the form
    Then the Create Project form is still open
    And no new Project has been saved
