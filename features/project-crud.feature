# Feature: Project CRUD
# Epic: Project and Task Management
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/project-crud.md

@project-and-task-management
Feature: Project CRUD

  As a terminal-first developer, I want to create, view, update, and delete
  projects, so that I can organise my work into named containers without
  leaving the terminal.

  @smoke @wip
  Scenario: Create a Project with a name only
    Given no Projects exist
    When the user creates a Project with the name "tuido core"
    Then a Project named "tuido core" exists
    And the Project has state Open

  @wip
  Scenario: Create a Project with an optional description
    Given no Projects exist
    When the user creates a Project with the name "tuido core" and description "Core domain work"
    Then a Project named "tuido core" exists with description "Core domain work"
    And the Project has state Open

  @wip
  Scenario: Create a Project with an optional due date
    Given no Projects exist
    When the user creates a Project with the name "tuido core" and due date "2026-05-01"
    Then a Project named "tuido core" exists with due date "2026-05-01"
    And the Project has state Open

  @wip
  Scenario: Two Projects may share the same name
    Given a Project named "tuido core" exists
    When the user creates a Project with the name "tuido core"
    Then two Projects named "tuido core" exist

  @wip
  Scenario: View a list of all Projects
    Given the following Projects exist:
      | name         | state  |
      | tuido core   | Open   |
      | tuido extras | Open   |
      | old work     | Closed |
    When the user views the Project list
    Then all three Projects are shown

  @wip
  Scenario: View the details of a single Project
    Given a Project named "tuido core" exists with description "Core domain work"
    When the user views the details of "tuido core"
    Then the Project name "tuido core" is shown
    And the description "Core domain work" is shown

  @wip
  Scenario: Update a Project's name, description, and due date
    Given a Project named "old name" exists
    When the user updates the Project name to "new name", description to "updated description", and due date to "2026-06-01"
    Then the Project has name "new name"
    And the Project has description "updated description"
    And the Project has due date "2026-06-01"

  @wip
  Scenario: Close an Open Project
    Given an Open Project named "tuido core" exists
    When the user closes the Project
    Then the Project has state Closed

  @wip
  Scenario: Reopen a Closed Project
    Given a Closed Project named "old work" exists
    When the user reopens the Project
    Then the Project has state Open

  @wip
  Scenario: Task state is not changed when a Project is closed
    Given an Open Project named "tuido core" exists
    And the Project has an Open Task and a Done Task
    When the user closes the Project
    Then the Open Task still has state Open
    And the Done Task still has state Done

  @wip
  Scenario: Task state is not changed when a Project is reopened
    Given a Closed Project named "old work" exists
    And the Project has an Open Task and a Done Task
    When the user reopens the Project
    Then the Open Task still has state Open
    And the Done Task still has state Done

  @wip
  Scenario: Delete a Project after confirming the action
    Given a Project named "tuido core" exists
    When the user requests to delete the Project
    And the user confirms the deletion
    Then the Project "tuido core" no longer exists

  @wip
  Scenario: Deleting a Project permanently removes all of its Tasks
    Given a Project named "tuido core" exists with two Tasks
    When the user requests to delete the Project
    And the user confirms the deletion
    Then the Project "tuido core" no longer exists
    And no Tasks from the Project remain

  @wip
  Scenario: Cancelling the delete confirmation leaves the Project unchanged
    Given a Project named "tuido core" exists
    When the user requests to delete the Project
    And the user cancels the deletion
    Then the Project "tuido core" still exists
