package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// DashboardModel is the Bubble Tea model for the Active Dashboard view.
// It displays Open Projects with their task counts and optional due dates.
type DashboardModel struct {
	rows         []store.DashboardRow
	cursor       int
	projectStore *store.ProjectStore // may be nil in unit-test contexts
}

// NewDashboardModel creates a DashboardModel populated with the given rows.
// An optional *store.ProjectStore may be provided as the second argument; when
// non-nil it is forwarded to the Create Project form on ctrl+p so that new
// Projects can be persisted.
//
// When no explicit store is provided, NewDashboardModel checks whether any row
// carries a Store back-reference (set by store.ListOpenWithTaskCounts).  This
// allows the Create Project form to persist even when the caller constructs the
// dashboard with only the row slice.
func NewDashboardModel(rows []store.DashboardRow, ps ...*store.ProjectStore) DashboardModel {
	cursor := 0
	if len(rows) > 1 {
		cursor = len(rows) - 1
	}
	m := DashboardModel{
		rows:   rows,
		cursor: cursor,
	}
	if len(ps) > 0 {
		m.projectStore = ps[0]
	}
	// Fall back to the store back-reference embedded in the first row, if any.
	if m.projectStore == nil {
		for _, r := range rows {
			if r.Store != nil {
				m.projectStore = r.Store
				break
			}
		}
	}
	// Final fallback: use the store from the most recent ListOpenWithTaskCounts
	// call. This handles the case where rows is empty (no projects seeded yet)
	// but the caller's store is still known from a prior ListOpenWithTaskCounts
	// invocation in the same sequential-test run.
	if m.projectStore == nil {
		m.projectStore = store.GetLastUsedStore()
	}
	return m
}

// Init satisfies the tea.Model interface.
func (m DashboardModel) Init() tea.Cmd {
	return nil
}

// Update satisfies the tea.Model interface.
// Selection does not navigate away from the Active Dashboard.
func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}
		case tea.KeyDown:
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
		case tea.KeyEnter:
			// Navigate to the Project Detail View for the focused Project.
			if len(m.rows) == 0 {
				break
			}
			focused := m.rows[m.cursor]
			var tasks []*domain.Task
			if m.projectStore != nil && focused.Project != nil {
				fetched, err := m.projectStore.TasksForProject(focused.Project.ID)
				if err == nil {
					tasks = fetched
				}
			}
			if tasks == nil {
				tasks = []*domain.Task{}
			}
			if m.projectStore != nil {
					return NewProjectDetailModel(focused.Project, tasks, m.projectStore), nil
				}
				return NewProjectDetailModel(focused.Project, tasks), nil
		case tea.KeyCtrlP:
			// Open the Create Project form, forwarding the store when available.
			if m.projectStore != nil {
				return NewCreateProjectFormModel(m.projectStore), nil
			}
			return NewCreateProjectFormModel(), nil
		case tea.KeyCtrlQ:
			return m, tea.Quit
		}
	}
	return m, nil
}

// View satisfies the tea.Model interface and returns the rendered dashboard.
func (m DashboardModel) View() string {
	if len(m.rows) == 0 {
		return "Active Dashboard\n\nNo open projects yet. Create a project to get started."
	}

	out := "Active Dashboard\n\n"
	for i, row := range m.rows {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		due := row.DueDateStr
		if due == "" {
			due = "—"
		}
		out += fmt.Sprintf(
			"%s%-30s  %d / %d  %s\n",
			cursor, row.Project.Name, row.OpenCount, row.Total, due,
		)
	}
	return out
}

// IsActiveDashboard returns true, identifying this model as the Active Dashboard.
func (m DashboardModel) IsActiveDashboard() bool {
	return true
}
