# Feature: Wire main.go
# Epic: Runnable TUI
# Stack: Go 1.23.4 / go test / godog v0.15.1
# Generated from: .craft/features/wire-main.md

@runnable-tui
Feature: Wire main.go

  As a terminal-first developer, I want to launch tuido with `go run .`,
  so that I can verify the app works end-to-end against a real database.

  Background:
    Given the tuido data directory exists
    And the database is initialised and migrated

  @smoke @wip
  Scenario: Launching the app opens the Active Dashboard
    Given there is at least one Open Project in the database
    When the application is started
    Then the Active Dashboard is displayed
    And no error is reported

  @wip
  Scenario: Active Dashboard shows Open Projects loaded from the database
    Given there are three Open Projects in the database
    When the application is started
    Then the Active Dashboard lists all three Open Projects

  @wip
  Scenario: Pressing ctrl+q quits the application cleanly
    Given the application is running and showing the Active Dashboard
    When the user presses "ctrl+q"
    Then the application exits without error

  @wip
  Scenario: Empty-state message is shown on first run with no data
    Given the database contains no Projects
    When the application is started
    Then the Active Dashboard displays the empty-state message

  @wip
  Scenario: App creates the data directory when it does not exist
    Given the tuido data directory does not exist
    When the application is started
    Then the data directory is created before the database is opened
    And the Active Dashboard is displayed

  @wip
  Scenario: Database failure prevents the TUI from starting
    Given the database cannot be opened
    When the application is started
    Then an error is written to the error output
    And the application exits with a non-zero status
    And the Active Dashboard is not displayed
