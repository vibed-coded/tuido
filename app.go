package tuido

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	_ "modernc.org/sqlite"

	"github.com/vibed-coded/tuido/internal/store"
	"github.com/vibed-coded/tuido/internal/tui"
)

// Run is the extracted application entry-point. It resolves the XDG data
// directory, opens SQLite, runs migrations, loads Open Projects, and starts
// the Bubble Tea TUI. It returns 0 on success, non-zero on failure.
//
// args may contain:
//   - "--quit-after-render": quit the program after the first render (used in tests)
//
// When stdout is not a real terminal (e.g. a bytes.Buffer in tests), the
// program always quits after the first render regardless of the flag.
func Run(args []string, stdout, stderr io.Writer) int {
	// Detect whether to quit after the first render.  The flag makes the
	// behaviour explicit in test scenarios; the TTY check ensures Run always
	// terminates when stdout is not a real terminal.
	quitAfterRender := false
	for _, a := range args {
		if a == "--quit-after-render" {
			quitAfterRender = true
		}
	}

	// If stdout is not a real TTY, always quit after rendering so that Run
	// returns promptly in test environments.
	if !isTerminal(stdout) {
		quitAfterRender = true
	}

	dbPath := resolveDBPath()

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		fmt.Fprintf(stderr, "error: create data directory: %v\n", err)
		return 1
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: open database: %v\n", err)
		return 1
	}
	defer db.Close()

	if err := store.Migrate(db); err != nil {
		fmt.Fprintf(stderr, "error: migrate database: %v\n", err)
		return 1
	}

	ps := store.NewProjectStore(db)
	activeRows, err := ps.ListOpenWithTaskCounts()
	if err != nil {
		fmt.Fprintf(stderr, "error: load projects: %v\n", err)
		return 1
	}

	historicalRows, err := ps.ListClosedWithTaskCounts()
	if err != nil {
		fmt.Fprintf(stderr, "error: load historical projects: %v\n", err)
		return 1
	}

	m := tui.NewAppModelWithStore(activeRows, ps, historicalRows)

	var model tea.Model = m
	if quitAfterRender {
		model = quitAfterRenderModel{inner: m}
	}

	opts := []tea.ProgramOption{
		tea.WithOutput(stdout),
	}
	if quitAfterRender {
		opts = append(opts, tea.WithInput(nil))
	} else {
		opts = append(opts, tea.WithInput(os.Stdin), tea.WithAltScreen())
	}

	p := tea.NewProgram(model, opts...)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(stderr, "error: program: %v\n", err)
		return 1
	}

	return 0
}

// isTerminal returns true when w is an *os.File connected to a real terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// resolveDBPath returns the path to the tuido database, respecting XDG_DATA_HOME.
// When XDG_DATA_HOME is unset it defaults to ~/.local/share.
func resolveDBPath() string {
	xdgDataHome := os.Getenv("XDG_DATA_HOME")
	if xdgDataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		xdgDataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(xdgDataHome, "tuido", "tuido.db")
}

// quitAfterRenderModel wraps a tea.Model and returns tea.Quit from Init so
// the program exits immediately after the first render. Used in tests.
type quitAfterRenderModel struct {
	inner tea.Model
}

func (q quitAfterRenderModel) Init() tea.Cmd {
	return tea.Quit
}

func (q quitAfterRenderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := q.inner.Update(msg)
	q.inner = updated
	return q, cmd
}

func (q quitAfterRenderModel) View() string {
	return q.inner.View()
}
