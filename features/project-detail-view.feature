# Feature: Project Detail View
# Epic: Epic 2 — Runnable TUI
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/project-detail-view.md

@runnable-tui
Feature: Project Detail View

  As a terminal-first developer, I want to open a Project and see its Tasks,
  so that I can review and act on the work inside it without leaving the terminal.

  Background:
    Given a Project named "API Refactor" with Open Tasks and Done Tasks

  @smoke @wip
  Scenario: Opening a Project from the Active Dashboard shows its header and summary
    Given the Active Dashboard is displayed with "API Refactor" focused
    When the user presses enter
    Then the Project Detail View is displayed
    And the project name "API Refactor" is shown as the header
    And a summary row shows the open task count, done task count, and due date

  @wip
  Scenario: Summary row omits due date when none is set
    Given the Active Dashboard is displayed with a Project that has no due date focused
    When the user presses enter
    Then the Project Detail View is displayed
    And the summary row shows the open task count and done task count
    And no due date is shown in the summary row

  @wip
  Scenario: Tasks are displayed in Position order
    Given the Active Dashboard is displayed with "API Refactor" focused
    When the user presses enter
    Then the Task list is displayed in Position order

  @wip
  Scenario: Done Tasks are rendered with strikethrough
    Given the Project Detail View is displayed for a Project with Done Tasks
    When the user views the Task list
    Then each Done Task is rendered with strikethrough
    And each Open Task is rendered without strikethrough

  @wip
  Scenario: Task list focus moves down with j
    Given the Project Detail View is displayed with the first Task focused
    When the user presses j
    Then focus moves to the next Task in the list

  @wip
  Scenario: Task list focus moves up with k
    Given the Project Detail View is displayed with the second Task focused
    When the user presses k
    Then focus moves to the previous Task in the list

  @wip
  Scenario: Pressing ctrl+a returns to the Active Dashboard
    Given the Project Detail View is displayed for "API Refactor"
    When the user presses ctrl+a
    Then the Active Dashboard is displayed
    And the Active Dashboard state is unchanged

  @wip
  Scenario: Opening a Project with no Tasks shows an empty-state message
    Given a Project named "Empty Sprint" with no Tasks
    And the Active Dashboard is displayed with "Empty Sprint" focused
    When the user presses enter
    Then the Project Detail View is displayed
    And an empty-state message is shown in place of the Task list
