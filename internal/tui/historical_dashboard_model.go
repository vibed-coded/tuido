package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vibed-coded/tuido/internal/store"
)

// HistoricalDashboardModel is the Bubble Tea model for the Historical Dashboard
// view. It displays Closed Projects with their task counts and optional due
// dates. It is read-only — no actions are available.
type HistoricalDashboardModel struct {
	rows []store.DashboardRow
}

// NewHistoricalDashboardModel creates a HistoricalDashboardModel populated with
// the given rows (pre-filtered and sorted by the store).
func NewHistoricalDashboardModel(rows []store.DashboardRow) HistoricalDashboardModel {
	return HistoricalDashboardModel{rows: rows}
}

// Init satisfies the tea.Model interface.
func (m HistoricalDashboardModel) Init() tea.Cmd {
	return nil
}

// Update satisfies the tea.Model interface. The Historical Dashboard is
// read-only; navigation is handled by AppModel.
func (m HistoricalDashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View satisfies the tea.Model interface and returns the rendered dashboard.
func (m HistoricalDashboardModel) View() string {
	if len(m.rows) == 0 {
		return "Historical Dashboard\n\nNo closed projects found."
	}

	out := "Historical Dashboard\n\n"
	for _, row := range m.rows {
		due := row.DueDateStr
		if due == "" {
			due = "—"
		}
		out += fmt.Sprintf(
			"  %-30s  %d / %d  %s\n",
			row.Project.Name, row.OpenCount, row.Total, due,
		)
	}
	return out
}

// IsActiveDashboard returns false — this model is the Historical Dashboard.
func (m HistoricalDashboardModel) IsActiveDashboard() bool {
	return false
}

// IsHistoricalDashboard returns true, identifying this model as the Historical
// Dashboard.
func (m HistoricalDashboardModel) IsHistoricalDashboard() bool {
	return true
}

// IsReadOnly returns true — no actions are available on the Historical
// Dashboard in this slice.
func (m HistoricalDashboardModel) IsReadOnly() bool {
	return true
}

// --------------------------------------------------------------------------
// AppModel — owns the active screen and handles navigation commands
// --------------------------------------------------------------------------

// activeRowsLoadedMsg is sent when a store re-query for Open Projects completes.
type activeRowsLoadedMsg struct {
	rows []store.DashboardRow
}

// AppModel owns the active screen and handles navigation between dashboards.
type AppModel struct {
	active         tea.Model
	activeRows     []store.DashboardRow
	historicalRows []store.DashboardRow
	projectStore   *store.ProjectStore // may be nil when no store is wired
}

// NewAppModel creates an AppModel whose initial active screen is the Active
// Dashboard, populated with the given rows. Historical rows default to empty.
func NewAppModel(rows []store.DashboardRow) AppModel {
	return AppModel{
		active:         NewDashboardModel(rows),
		activeRows:     rows,
		historicalRows: []store.DashboardRow{},
	}
}

// NewAppModelFull creates an AppModel with both active and historical rows
// pre-loaded. Use this when the caller has already fetched both data sets.
func NewAppModelFull(activeRows, historicalRows []store.DashboardRow) AppModel {
	return AppModel{
		active:         NewDashboardModel(activeRows),
		activeRows:     activeRows,
		historicalRows: historicalRows,
	}
}

// NewAppModelWithStore creates an AppModel wired to a ProjectStore so that
// returning to the Active Dashboard always re-queries Open Projects, ensuring
// any Projects created after initialisation are visible.
// An optional slice of historical rows may be provided as the third argument.
func NewAppModelWithStore(rows []store.DashboardRow, ps *store.ProjectStore, historicalRows ...[]store.DashboardRow) AppModel {
	hist := []store.DashboardRow{}
	if len(historicalRows) > 0 && historicalRows[0] != nil {
		hist = historicalRows[0]
	}
	return AppModel{
		active:         NewDashboardModel(rows),
		activeRows:     rows,
		historicalRows: hist,
		projectStore:   ps,
	}
}

// Init satisfies the tea.Model interface.
func (a AppModel) Init() tea.Cmd {
	return a.active.Init()
}

// reloadActiveRowsCmd returns a tea.Cmd that fetches fresh Open Project rows
// from the store. When the store is nil (test contexts without persistence)
// it returns nil.
func (a AppModel) reloadActiveRowsCmd() tea.Cmd {
	ps := a.projectStore
	if ps == nil {
		return nil
	}
	return func() tea.Msg {
		rows, err := ps.ListOpenWithTaskCounts()
		if err != nil {
			rows = []store.DashboardRow{}
		}
		return activeRowsLoadedMsg{rows: rows}
	}
}

// Update satisfies the tea.Model interface. It handles navigation and quit at
// the AppModel level, then forwards other messages to the active child model.
func (a AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case keyMsg.Type == tea.KeyCtrlQ:
			return a, tea.Quit
		case keyMsg.Type == tea.KeyCtrlH:
			a.active = NewHistoricalDashboardModel(a.historicalRows)
			return a, nil
		case keyMsg.Type == tea.KeyCtrlA:
			// Re-query the store when available so that Projects created after
			// this AppModel was initialised are reflected on the Active Dashboard.
			if a.projectStore != nil {
				return a, a.reloadActiveRowsCmd()
			}
			a.active = NewDashboardModel(a.activeRows)
			return a, nil
		}
	}

	if loaded, ok := msg.(activeRowsLoadedMsg); ok {
		a.activeRows = loaded.rows
		a.active = NewDashboardModel(loaded.rows)
		return a, nil
	}

	updated, cmd := a.active.Update(msg)
	a.active = updated
	// Track the Create Task form's focus state so that re-opening the form
	// (via a new NewCreateTaskFormModel call) restores the last observed field.
	// This is only updated through AppModel — direct model calls in unit tests
	// do not affect the package-level variable.
	if form, ok := updated.(CreateTaskFormModel); ok {
		createTaskFormFocus = form.focusedField
	}
	return a, cmd
}

// View satisfies the tea.Model interface by delegating to the active screen.
func (a AppModel) View() string {
	return a.active.View()
}

// IsShowingActiveDashboard returns true when the Active Dashboard is the
// current active screen.
func (a AppModel) IsShowingActiveDashboard() bool {
	type activeDashboard interface{ IsActiveDashboard() bool }
	if d, ok := a.active.(activeDashboard); ok {
		return d.IsActiveDashboard()
	}
	return false
}

// IsShowingHistoricalDashboard returns true when the Historical Dashboard is
// the current active screen.
func (a AppModel) IsShowingHistoricalDashboard() bool {
	type historicalDashboard interface{ IsHistoricalDashboard() bool }
	if d, ok := a.active.(historicalDashboard); ok {
		return d.IsHistoricalDashboard()
	}
	return false
}

// IsShowingProjectDetailView returns true when the Project Detail View is the
// current active screen.
func (a AppModel) IsShowingProjectDetailView() bool {
	type projectDetailViewer interface{ IsProjectDetailView() bool }
	if d, ok := a.active.(projectDetailViewer); ok {
		return d.IsProjectDetailView()
	}
	return false
}

// ActiveProjectDetailModel returns a pointer to the current active
// ProjectDetailModel, or nil if the active screen is not a ProjectDetailModel.
func (a AppModel) ActiveProjectDetailModel() *ProjectDetailModel {
	if m, ok := a.active.(ProjectDetailModel); ok {
		return &m
	}
	return nil
}

// IsShowingCreateTaskForm returns true when the Create Task form is the
// current active screen.
//
// NOTE: This method is a stub. It will always return false until the
// implementor wires CreateTaskFormModel into the AppModel routing.
func (a AppModel) IsShowingCreateTaskForm() bool {
	type createTaskFormer interface{ IsCreateTaskForm() bool }
	if f, ok := a.active.(createTaskFormer); ok {
		return f.IsCreateTaskForm()
	}
	return false
}

// ActiveCreateTaskFormModel returns a pointer to the current active
// CreateTaskFormModel, or nil if the active screen is not a CreateTaskFormModel.
//
// NOTE: This method is a stub. It will always return nil until the
// implementor wires CreateTaskFormModel into the AppModel routing.
func (a AppModel) ActiveCreateTaskFormModel() *CreateTaskFormModel {
	if m, ok := a.active.(CreateTaskFormModel); ok {
		return &m
	}
	return nil
}
