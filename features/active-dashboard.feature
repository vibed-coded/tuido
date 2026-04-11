# Feature: Active Dashboard
# Epic: Project and Task Management
# Stack: Go 1.23.4 / go test / godog (github.com/cucumber/godog v0.15.1)
# Generated from: .craft/features/active-dashboard.md

@project-and-task-management
Feature: Active Dashboard

  As a terminal-first developer, I want a dashboard that shows all my Open Projects at a glance,
  so that I can immediately see where active work stands without navigating into each project.

  @smoke @wip
  Scenario: Active Dashboard displays Open Projects with task counts and due date
    Given Open Projects exist with Tasks in various states and optional due dates
    When the application starts
    Then the Active Dashboard is shown
    And each row shows the project name, the count of Open Tasks, the total of Open and Done Tasks, and the due date

  @wip
  Scenario: Active Dashboard is the landing view on application start
    Given the application has not been started
    When the application starts
    Then the Active Dashboard is the first view presented to the user

  @wip
  Scenario: Closed Projects are excluded from the Active Dashboard
    Given an Open Project and a Closed Project both exist
    When the Active Dashboard is displayed
    Then only the Open Project appears in the dashboard

  @wip
  Scenario: Projects with a due date are ordered before Projects without one
    Given an Open Project without a due date
    And an Open Project with a due date set
    When the Active Dashboard is displayed
    Then the Project with a due date appears above the Project without a due date

  @wip
  Scenario: Open Projects with due dates are ordered by due date ascending
    Given three Open Projects with due dates set on different days
    When the Active Dashboard is displayed
    Then the Projects are listed in ascending due date order

  @wip
  Scenario: Open Projects without a due date are ordered by ID ascending
    Given three Open Projects with no due date set
    When the Active Dashboard is displayed
    Then the Projects are listed in ascending ID order

  @wip
  Scenario: Closed Tasks are excluded from task count totals
    Given an Open Project with one Open Task, one Done Task, and one Closed Task
    When the Active Dashboard is displayed
    Then the task count for that Project shows 1 Open and 2 total

  @wip
  Scenario: Project with no Tasks shows zero task counts
    Given an Open Project that has no Tasks
    When the Active Dashboard is displayed
    Then the task count for that Project shows 0 Open and 0 total

  @wip
  Scenario: Empty state call-to-action is shown when no Open Projects exist
    Given no Open Projects exist
    When the Active Dashboard is displayed
    Then a call-to-action message prompts the user to create a Project

