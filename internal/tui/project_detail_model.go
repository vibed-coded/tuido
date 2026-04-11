package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// ProjectDetailModel is the Bubble Tea model for the Project Detail View.
// It displays a single Project's header, summary row, and Task list in Position
// order. Done Tasks are rendered with strikethrough.
type ProjectDetailModel struct {
	project      *domain.Project
	tasks        []*domain.Task
	cursor       int
	projectStore *store.ProjectStore // may be nil in unit-test contexts
}

// NewProjectDetailModel creates a ProjectDetailModel for the given Project and
// its Tasks. Tasks are sorted by Position ascending inside the model.
// An optional *store.ProjectStore may be provided; when non-nil it is forwarded
// to the Create Task form opened by ctrl+c.
func NewProjectDetailModel(project *domain.Project, tasks []*domain.Task, ps ...*store.ProjectStore) ProjectDetailModel {
	sorted := make([]*domain.Task, len(tasks))
	copy(sorted, tasks)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Position < sorted[j].Position
	})
	m := ProjectDetailModel{
		project: project,
		tasks:   sorted,
		cursor:  0,
	}
	if len(ps) > 0 {
		m.projectStore = ps[0]
	}
	return m
}

// Init satisfies the tea.Model interface.
func (m ProjectDetailModel) Init() tea.Cmd {
	return nil
}

// Update satisfies the tea.Model interface.
// Handles: Down (cursor down), Up (cursor up), ctrl+a (return to Active Dashboard),
// ctrl+c (open Create Task form).
func (m ProjectDetailModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case keyMsg.Type == tea.KeyDown:
			if m.cursor < len(m.tasks)-1 {
				m.cursor++
			}
		case keyMsg.Type == tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}
		case keyMsg.Type == tea.KeyCtrlA:
			// Signal return to the Active Dashboard by returning an empty
			// DashboardModel. AppModel intercepts ctrl+a before forwarding,
			// but if it ever reaches here we return a non-detail model.
			return NewDashboardModel([]store.DashboardRow{}), nil
		case keyMsg.Type == tea.KeyCtrlC:
			// Open the Create Task form, forwarding the store when available.
			if m.projectStore != nil {
				return NewCreateTaskFormModel(m.project, m.projectStore), nil
			}
			return NewCreateTaskFormModel(m.project), nil
		}
	}
	return m, nil
}

// View satisfies the tea.Model interface and returns the rendered Project Detail
// View. The header contains the project name. The summary row shows open task
// count, done task count, and optional due date. Tasks are listed in Position
// order; Done Tasks use strikethrough rendering.
func (m ProjectDetailModel) View() string {
	var b strings.Builder

	// Header: project name.
	b.WriteString(m.project.Name)
	b.WriteString("\n\n")

	// Summary row.
	openCount := 0
	doneCount := 0
	for _, t := range m.tasks {
		switch t.State {
		case domain.StateOpen:
			openCount++
		case domain.StateDone:
			doneCount++
		}
	}
	summary := fmt.Sprintf("Open: %d  Done: %d", openCount, doneCount)
	if m.project.DueDate != nil {
		summary += fmt.Sprintf("  Due: %s", m.project.DueDate.Format("2006-01-02"))
	}
	b.WriteString(summary)
	b.WriteString("\n\n")

	// Task list or empty state.
	if len(m.tasks) == 0 {
		b.WriteString("No tasks yet. Add a task to get started.")
		return b.String()
	}

	strikethrough := lipgloss.NewStyle().Strikethrough(true)

	for i, t := range m.tasks {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		name := t.Name
		if t.State == domain.StateDone {
			name = strikethrough.Render(name)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, name))
	}

	return b.String()
}

// IsProjectDetailView returns true, identifying this model as the Project
// Detail View.
func (m ProjectDetailModel) IsProjectDetailView() bool {
	return true
}

// IsActiveDashboard returns false — this model is not the Active Dashboard.
func (m ProjectDetailModel) IsActiveDashboard() bool {
	return false
}

// FocusedTaskIndex returns the zero-based index of the currently focused Task
// in the Task list.
func (m ProjectDetailModel) FocusedTaskIndex() int {
	return m.cursor
}

// RendersDoneTasksWithStrikethrough returns true when the model applies
// strikethrough styling to Done Tasks in View().
func (m ProjectDetailModel) RendersDoneTasksWithStrikethrough() bool {
	for _, t := range m.tasks {
		if t.State == domain.StateDone {
			return true
		}
	}
	return false
}

// RendersOpenTasksWithStrikethrough returns false — Open Tasks are never
// rendered with strikethrough.
func (m ProjectDetailModel) RendersOpenTasksWithStrikethrough() bool {
	return false
}

// IsShowingEmptyState returns true when the project has no Tasks and the
// View renders an empty-state message instead of a task list.
func (m ProjectDetailModel) IsShowingEmptyState() bool {
	return len(m.tasks) == 0
}
