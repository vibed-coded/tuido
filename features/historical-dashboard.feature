# Feature: Historical Dashboard
# Epic: Project and Task Management
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/historical-dashboard.md

@project-and-task-management
Feature: Historical Dashboard

  As a terminal-first developer, I want a dashboard that shows all my Closed Projects,
  so that I can review abandoned or cancelled work without it cluttering the Active Dashboard.

  Background:
    Given the application is running

  @smoke @wip
  Scenario: Navigating from the Active Dashboard to the Historical Dashboard
    Given the Active Dashboard is displayed
    When the user presses "ctrl+h"
    Then the Historical Dashboard is displayed

  @wip
  Scenario: Navigating from the Historical Dashboard back to the Active Dashboard
    Given the Historical Dashboard is displayed
    When the user presses "ctrl+a"
    Then the Active Dashboard is displayed

  @wip
  Scenario: Historical Dashboard shows only Closed Projects
    Given a Closed Project named "Alpha"
    And an Open Project named "Beta"
    When the Historical Dashboard is displayed
    Then "Alpha" appears in the project list
    And "Beta" does not appear in the project list

  @wip
  Scenario: Each row displays project name, task counts, and due date
    Given a Closed Project named "Gamma" with a due date of "2026-06-30"
    And the Project has 2 Open Tasks and 3 Done Tasks
    When the Historical Dashboard is displayed
    Then the row for "Gamma" shows the task count "2 / 5"
    And the row for "Gamma" shows the due date "2026-06-30"

  @wip
  Scenario: Row for a project with no due date omits the due date
    Given a Closed Project named "Delta" with no due date
    When the Historical Dashboard is displayed
    Then the row for "Delta" shows no due date

  @wip
  Scenario: Closed Tasks are excluded from task count totals
    Given a Closed Project named "Epsilon"
    And the Project has 1 Open Task, 2 Done Tasks, and 3 Closed Tasks
    When the Historical Dashboard is displayed
    Then the row for "Epsilon" shows the task count "1 / 3"

  @wip
  Scenario: Project with no Tasks shows a zero task count
    Given a Closed Project named "Zeta" with no Tasks
    When the Historical Dashboard is displayed
    Then the row for "Zeta" shows the task count "0 / 0"

  @wip
  Scenario: Projects are ordered by name ascending
    Given a Closed Project named "Zebra"
    And a Closed Project named "Apple"
    And a Closed Project named "Mango"
    When the Historical Dashboard is displayed
    Then the project list order is "Apple", "Mango", "Zebra"

  @wip
  Scenario: Empty-state message is shown when there are no Closed Projects
    Given no Closed Projects exist
    When the Historical Dashboard is displayed
    Then an empty-state message is shown

  @wip
  Scenario: Historical Dashboard offers no actions
    Given a Closed Project named "Eta"
    And the Historical Dashboard is displayed
    Then no actions are available for the Project
