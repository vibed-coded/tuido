package acceptance_test

// Acceptance tests for Feature: Wire main.go
// Gherkin source: features/wire-main.feature
//
// These tests exercise the full vertical slice from process entry-point to TUI
// render:
//   run(args, stdout, stderr) int  ← extracted entry-point (does not exist yet)
//   → XDG directory creation
//   → SQLite open + Migrate
//   → ProjectStore.ListOpenWithTaskCounts
//   → tui.DashboardModel render
//
// Each scenario gets a fresh wireMainWorld with a real on-disk temp database.
// The :memory: DSN is intentionally NOT used because several scenarios depend
// on real file-system paths (XDG directory creation, path resolution).
//
// The `run` function called below does not exist yet.  The file will fail to
// compile, which is the correct failing state for a test-writer handoff.

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"

	// run is the extracted application entry-point declared in main.go.
	// It does not exist yet; the import will cause a compile error until
	// the implementor writes it.
	tuido "github.com/vibed-coded/tuido"
)

// --------------------------------------------------------------------------
// Test world
// --------------------------------------------------------------------------

type wireMainWorld struct {
	// tempDir is a real on-disk temp directory that acts as $XDG_DATA_HOME.
	tempDir string

	// dbPath is the expected path of the database file inside tempDir.
	dbPath string

	// db is an open handle used by Given steps to seed data before run().
	// It is nil when the scenario tests directory-does-not-exist paths.
	db *sql.DB

	// projectStore wraps db for data seeding.
	projectStore *store.ProjectStore

	// stdout and stderr capture the output of run().
	stdout bytes.Buffer
	stderr bytes.Buffer

	// exitCode is the value returned by run().
	exitCode int

	// appStarted records whether run() was called in the When step.
	appStarted bool

	// dirShouldNotExist signals the "directory does not exist" scenario;
	// when true the Given step does NOT create tempDir before run().
	dirShouldNotExist bool
}

// newWireMainWorld creates a fresh world with a real temp directory that
// stands in for $XDG_DATA_HOME.
func newWireMainWorld(t *testing.T) *wireMainWorld {
	t.Helper()

	dir := t.TempDir() // cleaned up automatically by testing framework
	dbPath := filepath.Join(dir, "tuido", "tuido.db")

	return &wireMainWorld{
		tempDir: dir,
		dbPath:  dbPath,
	}
}

// openSeededDB opens (and migrates) the database at w.dbPath so that Given
// steps can insert seed data before run() is called.
func (w *wireMainWorld) openSeededDB(t *testing.T) error {
	t.Helper()

	// Ensure the tuido sub-directory exists for the seed connection.
	if err := os.MkdirAll(filepath.Dir(w.dbPath), 0o755); err != nil {
		return fmt.Errorf("create db dir for seeding: %w", err)
	}

	db, err := sql.Open("sqlite", w.dbPath)
	if err != nil {
		return fmt.Errorf("open seed db: %w", err)
	}
	if err := store.Migrate(db); err != nil {
		_ = db.Close()
		return fmt.Errorf("migrate seed db: %w", err)
	}

	w.db = db
	w.projectStore = store.NewProjectStore(db)
	return nil
}

// callRun invokes the extracted entry-point with XDG_DATA_HOME pointed at
// w.tempDir, then records the exit code.
func (w *wireMainWorld) callRun(t *testing.T) {
	t.Helper()

	// Override the XDG_DATA_HOME env var so run() uses our temp directory.
	t.Setenv("XDG_DATA_HOME", w.tempDir)

	w.exitCode = tuido.Run([]string{}, &w.stdout, &w.stderr)
	w.appStarted = true
}

// --------------------------------------------------------------------------
// Background steps
// --------------------------------------------------------------------------

// Background: Given the tuido data directory exists
func (w *wireMainWorld) theTuidoDataDirectoryExists(ctx context.Context) error {
	// Create the directory that would normally be $XDG_DATA_HOME/tuido.
	dir := filepath.Join(w.tempDir, "tuido")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create tuido data dir: %w", err)
	}
	return nil
}

// Background: And the database is initialised and migrated
func (w *wireMainWorld) theDatabaseIsInitialisedAndMigrated(ctx context.Context) error {
	// For scenarios that need a pre-existing, migrated database.
	// If w.db is already open (e.g. dirShouldNotExist scenario), skip.
	if w.dirShouldNotExist {
		return nil
	}
	if w.db != nil {
		return nil
	}

	// The testing.T is not available in godog step functions; use a sentinel
	// open that mirrors openSeededDB without t.Helper().
	if err := os.MkdirAll(filepath.Dir(w.dbPath), 0o755); err != nil {
		return fmt.Errorf("create db dir: %w", err)
	}
	db, err := sql.Open("sqlite", w.dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	if err := store.Migrate(db); err != nil {
		_ = db.Close()
		return fmt.Errorf("migrate: %w", err)
	}
	w.db = db
	w.projectStore = store.NewProjectStore(db)
	return nil
}

// --------------------------------------------------------------------------
// Given steps
// --------------------------------------------------------------------------

// Scenario: Launching the app opens the Active Dashboard
// Scenario: Active Dashboard shows Open Projects loaded from the database
// Given there is at least one Open Project in the database
func (w *wireMainWorld) thereIsAtLeastOneOpenProjectInTheDatabase(ctx context.Context) error {
	if w.projectStore == nil {
		return fmt.Errorf("database not initialised before seeding")
	}
	_, err := w.projectStore.Create("Seed Project", "", nil)
	return err
}

// Given there are three Open Projects in the database
func (w *wireMainWorld) thereAreThreeOpenProjectsInTheDatabase(ctx context.Context) error {
	if w.projectStore == nil {
		return fmt.Errorf("database not initialised before seeding")
	}
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		if _, err := w.projectStore.Create(name, "", nil); err != nil {
			return fmt.Errorf("seed project %q: %w", name, err)
		}
	}
	return nil
}

// Scenario: Pressing ctrl+q quits the application cleanly
// Given the application is running and showing the Active Dashboard
func (w *wireMainWorld) theApplicationIsRunningAndShowingTheActiveDashboard(ctx context.Context) error {
	// For the quit scenario, the app needs to be in a running state.
	// run() is called in the When step; this Given just ensures the DB has at
	// least one project so the Active Dashboard renders.
	if w.projectStore == nil {
		return fmt.Errorf("database not initialised before seeding")
	}
	_, err := w.projectStore.Create("Running Project", "", nil)
	return err
}

// Scenario: Empty-state message is shown on first run with no data
// Given the database contains no Projects
func (w *wireMainWorld) theDatabaseContainsNoProjects(ctx context.Context) error {
	// The background step already created and migrated the DB; no seeding needed.
	if w.projectStore == nil {
		return fmt.Errorf("database not initialised")
	}
	rows, err := w.projectStore.ListOpenWithTaskCounts()
	if err != nil {
		return err
	}
	if len(rows) != 0 {
		return fmt.Errorf("expected empty database, found %d open project(s)", len(rows))
	}
	return nil
}

// Scenario: App creates the data directory when it does not exist
// Given the tuido data directory does not exist
func (w *wireMainWorld) theTuidoDataDirectoryDoesNotExist(ctx context.Context) error {
	// Remove the tuido sub-directory that the background step may have created.
	dir := filepath.Join(w.tempDir, "tuido")
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove tuido dir: %w", err)
	}
	w.dirShouldNotExist = true
	w.db = nil
	w.projectStore = nil
	return nil
}

// Scenario: Database failure prevents the TUI from starting
// Given the database cannot be opened
func (w *wireMainWorld) theDatabaseCannotBeOpened(ctx context.Context) error {
	// Replace the database file with a directory of the same name so that
	// SQLite open will fail (a directory is not a valid database file).
	if err := os.Remove(w.dbPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove db file before blocking: %w", err)
	}
	if err := os.MkdirAll(w.dbPath, 0o755); err != nil {
		return fmt.Errorf("create dir at db path to block open: %w", err)
	}
	return nil
}

// --------------------------------------------------------------------------
// When steps
// --------------------------------------------------------------------------

// When the application is started
func (w *wireMainWorld) theApplicationIsStarted(ctx context.Context) error {
	// XDG_DATA_HOME is set inside callRun via t.Setenv — but in godog step
	// functions we don't have *testing.T.  Set the env var directly.
	os.Setenv("XDG_DATA_HOME", w.tempDir) //nolint:errcheck // test helper
	w.exitCode = tuido.Run([]string{}, &w.stdout, &w.stderr)
	w.appStarted = true
	return nil
}

// When the user presses "ctrl+q"
func (w *wireMainWorld) theUserPressesCtrlQ(ctx context.Context) error {
	// The application is started with a synthetic ctrl+q key injected so it quits
	// immediately after rendering.  run() must accept an args slice that allows
	// the test to signal a quit event without a real TTY.
	os.Setenv("XDG_DATA_HOME", w.tempDir) //nolint:errcheck // test helper
	w.exitCode = tuido.Run([]string{"--quit-after-render"}, &w.stdout, &w.stderr)
	w.appStarted = true
	return nil
}

// --------------------------------------------------------------------------
// Then steps
// --------------------------------------------------------------------------

// Then the Active Dashboard is displayed
func (w *wireMainWorld) theActiveDashboardIsDisplayedWireMain(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting output")
	}
	// The Active Dashboard renders project rows or the empty-state message.
	// Confirm there is non-empty stdout output.
	if strings.TrimSpace(w.stdout.String()) == "" {
		return fmt.Errorf("expected Active Dashboard output on stdout, got blank")
	}
	return nil
}

// Then no error is reported
func (w *wireMainWorld) noErrorIsReported(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting errors")
	}
	if w.exitCode != 0 {
		return fmt.Errorf("expected exit code 0, got %d; stderr: %s", w.exitCode, w.stderr.String())
	}
	if strings.TrimSpace(w.stderr.String()) != "" {
		return fmt.Errorf("expected empty stderr, got: %s", w.stderr.String())
	}
	return nil
}

// Then the Active Dashboard lists all three Open Projects
func (w *wireMainWorld) theActiveDashboardListsAllThreeOpenProjects(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting output")
	}
	out := w.stdout.String()
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		if !strings.Contains(out, name) {
			return fmt.Errorf("expected Active Dashboard to list project %q; stdout:\n%s", name, out)
		}
	}
	return nil
}

// Then the application exits without error
func (w *wireMainWorld) theApplicationExitsWithoutError(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting exit")
	}
	if w.exitCode != 0 {
		return fmt.Errorf("expected exit code 0, got %d; stderr: %s", w.exitCode, w.stderr.String())
	}
	return nil
}

// Then the Active Dashboard displays the empty-state message
func (w *wireMainWorld) theActiveDashboardDisplaysTheEmptyStateMessage(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting output")
	}
	out := w.stdout.String()
	if strings.TrimSpace(out) == "" {
		return fmt.Errorf("expected an empty-state message on stdout, got blank")
	}
	lower := strings.ToLower(out)
	if !strings.Contains(lower, "project") {
		return fmt.Errorf("expected empty-state message to mention 'project', got:\n%s", out)
	}
	return nil
}

// Then the data directory is created before the database is opened
func (w *wireMainWorld) theDataDirectoryIsCreatedBeforeTheDatabaseIsOpened(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting directory creation")
	}
	dir := filepath.Join(w.tempDir, "tuido")
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return fmt.Errorf("expected tuido data directory to be created at %s, but it does not exist", dir)
	}
	if err != nil {
		return fmt.Errorf("stat tuido dir: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("expected %s to be a directory, got file", dir)
	}
	return nil
}

// Then an error is written to the error output
func (w *wireMainWorld) anErrorIsWrittenToTheErrorOutput(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting error output")
	}
	if strings.TrimSpace(w.stderr.String()) == "" {
		return fmt.Errorf("expected an error message on stderr, got blank")
	}
	return nil
}

// Then the application exits with a non-zero status
func (w *wireMainWorld) theApplicationExitsWithANonZeroStatus(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting exit code")
	}
	if w.exitCode == 0 {
		return fmt.Errorf("expected non-zero exit code, got 0")
	}
	return nil
}

// Then the Active Dashboard is not displayed
func (w *wireMainWorld) theActiveDashboardIsNotDisplayed(ctx context.Context) error {
	if !w.appStarted {
		return fmt.Errorf("application was not started before asserting output absence")
	}
	// When the DB fails to open, run() must write to stderr and return non-zero
	// without rendering the TUI to stdout.
	out := strings.TrimSpace(w.stdout.String())
	if out != "" {
		return fmt.Errorf("expected no Active Dashboard output on stdout, got:\n%s", out)
	}
	return nil
}

// --------------------------------------------------------------------------
// Godog suite wiring
// --------------------------------------------------------------------------

func initializeWireMainScenario(w *wireMainWorld) func(*godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		// Background
		sc.Step(`^the tuido data directory exists$`, w.theTuidoDataDirectoryExists)
		sc.Step(`^the database is initialised and migrated$`, w.theDatabaseIsInitialisedAndMigrated)

		// Given
		sc.Step(`^there is at least one Open Project in the database$`, w.thereIsAtLeastOneOpenProjectInTheDatabase)
		sc.Step(`^there are three Open Projects in the database$`, w.thereAreThreeOpenProjectsInTheDatabase)
		sc.Step(`^the application is running and showing the Active Dashboard$`, w.theApplicationIsRunningAndShowingTheActiveDashboard)
		sc.Step(`^the database contains no Projects$`, w.theDatabaseContainsNoProjects)
		sc.Step(`^the tuido data directory does not exist$`, w.theTuidoDataDirectoryDoesNotExist)
		sc.Step(`^the database cannot be opened$`, w.theDatabaseCannotBeOpened)

		// When
		sc.Step(`^the application is started$`, w.theApplicationIsStarted)
		sc.Step(`^the user presses "ctrl\+q"$`, w.theUserPressesCtrlQ)

		// Then
		sc.Step(`^the Active Dashboard is displayed$`, w.theActiveDashboardIsDisplayedWireMain)
		sc.Step(`^no error is reported$`, w.noErrorIsReported)
		sc.Step(`^the Active Dashboard lists all three Open Projects$`, w.theActiveDashboardListsAllThreeOpenProjects)
		sc.Step(`^the application exits without error$`, w.theApplicationExitsWithoutError)
		sc.Step(`^the Active Dashboard displays the empty-state message$`, w.theActiveDashboardDisplaysTheEmptyStateMessage)
		sc.Step(`^the data directory is created before the database is opened$`, w.theDataDirectoryIsCreatedBeforeTheDatabaseIsOpened)
		sc.Step(`^an error is written to the error output$`, w.anErrorIsWrittenToTheErrorOutput)
		sc.Step(`^the application exits with a non-zero status$`, w.theApplicationExitsWithANonZeroStatus)
		sc.Step(`^the Active Dashboard is not displayed$`, w.theActiveDashboardIsNotDisplayed)
	}
}

func TestWireMain(t *testing.T) {
	suite := godog.TestSuite{
		Name: "wire-main",
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			w := newWireMainWorld(t)
			sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
				if w.db != nil {
					_ = w.db.Close()
				}
				// Reset XDG_DATA_HOME after each scenario so scenarios are isolated.
				os.Unsetenv("XDG_DATA_HOME") //nolint:errcheck // test helper
				return ctx, nil
			})
			initializeWireMainScenario(w)(sc)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../features/wire-main.feature"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("godog scenarios failed")
	}
}

// Ensure domain import is used (referenced in seeding helpers via domain.StateOpen etc.)
var _ = domain.StateOpen
