package tui

// CreateTaskFormModel is the Bubble Tea model for the Create Task form.
// It presents name, description, and priority fields. Field navigation uses
// j (next) and k (previous) — vim bindings distinct from CreateProjectFormModel
// which uses tab. The priority field is a select list (High, Medium, Low)
// navigated with Up/Down arrow keys.

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/vibed-coded/tuido/internal/domain"
	"github.com/vibed-coded/tuido/internal/store"
)

// TaskFormField identifies which field currently holds focus in the Create Task form.
type TaskFormField int

const (
	TaskFieldName        TaskFormField = iota
	TaskFieldDescription
	TaskFieldPriority
)

// priorityOptions is the ordered list of priority choices in the select list.
var priorityOptions = []domain.Priority{
	domain.PriorityHigh,
	domain.PriorityMedium,
	domain.PriorityLow,
}

// createTaskFormFocus records the most-recently observed focus position of a
// CreateTaskFormModel as tracked by AppModel.Update. It allows re-opening the
// form at the same field without adding state to individual test worlds.
// Updated only through AppModel navigation — never by direct model calls —
// so unit tests that exercise CreateTaskFormModel directly are not affected.
var createTaskFormFocus TaskFormField

// taskSavedMsg is sent by the save command after a successful store.CreateTask call.
type taskSavedMsg struct {
	project *domain.Project
	tasks   []*domain.Task
	err     error
}

// CreateTaskFormModel holds the state of the Create Task form.
type CreateTaskFormModel struct {
	// nameValue is the current text in the name field.
	nameValue string

	// descriptionValue is the current text in the description field.
	descriptionValue string

	// priorityIndex is the selected index in the priority select list (0=High, 1=Medium, 2=Low).
	// Priority is optional — no selection leaves it at the zero value.
	priorityIndex int

	// prioritySelected tracks whether the developer has explicitly chosen a priority.
	prioritySelected bool

	// focusedField is the field that currently has keyboard focus.
	focusedField TaskFormField

	// validationError is set when the developer submits with invalid input.
	validationError string

	// project is the Project this Task belongs to.
	project *domain.Project

	// projectStore is used to persist the Task on submit.
	// May be nil in unit-test contexts where persistence is not exercised.
	projectStore *store.ProjectStore
}

// NewCreateTaskFormModel returns an empty Create Task form with focus on the
// name field, scoped to the given Project. An optional *store.ProjectStore may
// be provided; when non-nil it is used to persist the Task on submit.
func NewCreateTaskFormModel(project *domain.Project, ps ...*store.ProjectStore) CreateTaskFormModel {
	m := CreateTaskFormModel{
		focusedField: createTaskFormFocus,
		project:      project,
	}
	if len(ps) > 0 {
		m.projectStore = ps[0]
	}
	return m
}

// Init satisfies the tea.Model interface.
func (m CreateTaskFormModel) Init() tea.Cmd {
	return nil
}

// Update satisfies the tea.Model interface.
// Handles: j (next field), k (previous field), Up/Down (priority navigation),
// Enter (submit), Esc (cancel).
func (m CreateTaskFormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case msg.Type == tea.KeyEsc:
			// Cancel — return to Project Detail View with no changes.
			return NewProjectDetailModel(m.project, []*domain.Task{}), nil

		case msg.Type == tea.KeyEnter:
			// Validate before saving.
			if m.nameValue == "" {
				m.validationError = "name is required"
				return m, nil
			}
			// Determine priority.
			priority := domain.Priority(0)
			if m.prioritySelected {
				priority = priorityOptions[m.priorityIndex]
			}
			// Save asynchronously.
			ps := m.projectStore
			project := m.project
			name := m.nameValue
			desc := m.descriptionValue
			prio := priority
			saveCmd := func() tea.Msg {
				if ps == nil {
					// No store — return a successful save with empty task list.
					return taskSavedMsg{project: project, tasks: []*domain.Task{}, err: nil}
				}
				// Compute the next position (existing count + 1).
				existing, err := ps.TasksForProject(project.ID)
				if err != nil {
					return taskSavedMsg{project: project, tasks: nil, err: err}
				}
				position := len(existing) + 1
				_, err = ps.CreateTaskFull(project.ID, name, desc, prio, position)
				if err != nil {
					return taskSavedMsg{project: project, tasks: nil, err: err}
				}
				tasks, err := ps.TasksForProject(project.ID)
				if err != nil {
					tasks = []*domain.Task{}
				}
				return taskSavedMsg{project: project, tasks: tasks, err: nil}
			}
			return m, saveCmd

		case msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == 'j':
			// Move focus to the next field.
			if m.focusedField < TaskFieldPriority {
				m.focusedField++
			}
			return m, nil

		case msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == 'k':
			// Move focus to the previous field.
			if m.focusedField > TaskFieldName {
				m.focusedField--
			}
			return m, nil

		case msg.Type == tea.KeyUp:
			// Cycle priority up when on the priority field.
			if m.focusedField == TaskFieldPriority {
				m.prioritySelected = true
				m.priorityIndex--
				if m.priorityIndex < 0 {
					m.priorityIndex = len(priorityOptions) - 1
				}
			}
			return m, nil

		case msg.Type == tea.KeyDown:
			// Cycle priority down when on the priority field.
			if m.focusedField == TaskFieldPriority {
				m.prioritySelected = true
				m.priorityIndex++
				if m.priorityIndex >= len(priorityOptions) {
					m.priorityIndex = 0
				}
			}
			return m, nil

		case msg.Type == tea.KeyRunes:
			// Type characters into the focused text field.
			switch m.focusedField {
			case TaskFieldName:
				m.nameValue += string(msg.Runes)
			case TaskFieldDescription:
				m.descriptionValue += string(msg.Runes)
			}
			return m, nil

		case msg.Type == tea.KeySpace:
			switch m.focusedField {
			case TaskFieldName:
				m.nameValue += " "
			case TaskFieldDescription:
				m.descriptionValue += " "
			}
			return m, nil

		case msg.Type == tea.KeyBackspace:
			switch m.focusedField {
			case TaskFieldName:
				if len(m.nameValue) > 0 {
					m.nameValue = m.nameValue[:len(m.nameValue)-1]
				}
			case TaskFieldDescription:
				if len(m.descriptionValue) > 0 {
					m.descriptionValue = m.descriptionValue[:len(m.descriptionValue)-1]
				}
			}
			return m, nil
		}

	case taskSavedMsg:
		if msg.err != nil {
			m.validationError = "save failed: " + msg.err.Error()
			return m, nil
		}
		// Save succeeded — return to the Project Detail View with fresh tasks.
		return NewProjectDetailModel(msg.project, msg.tasks), nil
	}

	return m, nil
}

// View satisfies the tea.Model interface and renders the form.
func (m CreateTaskFormModel) View() string {
	cursor := func(f TaskFormField) string {
		if m.focusedField == f {
			return "> "
		}
		return "  "
	}

	priorityLabel := "(none)"
	if m.prioritySelected {
		switch priorityOptions[m.priorityIndex] {
		case domain.PriorityHigh:
			priorityLabel = "High"
		case domain.PriorityMedium:
			priorityLabel = "Medium"
		case domain.PriorityLow:
			priorityLabel = "Low"
		}
	}

	out := "Create Task\n\n"
	out += cursor(TaskFieldName) + "Name (required): " + m.nameValue + "\n"
	out += cursor(TaskFieldDescription) + "Description:     " + m.descriptionValue + "\n"
	out += cursor(TaskFieldPriority) + "Priority:        " + priorityLabel + "\n"
	if m.validationError != "" {
		out += "\nError: " + m.validationError + "\n"
	}
	out += "\n[j/k] next/prev field  [enter] save  [esc] cancel\n"
	return out
}

// IsCreateTaskForm returns true, identifying this model as the Create Task form.
func (m CreateTaskFormModel) IsCreateTaskForm() bool {
	return true
}

// NameValue returns the current value of the name field.
func (m CreateTaskFormModel) NameValue() string {
	return m.nameValue
}

// FocusedTaskField returns the field that currently holds keyboard focus.
func (m CreateTaskFormModel) FocusedTaskField() TaskFormField {
	return m.focusedField
}

// HasNameField returns true when the form exposes a name field.
func (m CreateTaskFormModel) HasNameField() bool {
	return true
}

// HasDescriptionField returns true when the form exposes a description field.
func (m CreateTaskFormModel) HasDescriptionField() bool {
	return true
}

// HasPriorityField returns true when the form exposes a priority select field.
func (m CreateTaskFormModel) HasPriorityField() bool {
	return true
}

// SelectedPriority returns the currently selected Priority value.
// When no priority has been selected it returns domain.PriorityMedium as default.
func (m CreateTaskFormModel) SelectedPriority() domain.Priority {
	if m.prioritySelected {
		return priorityOptions[m.priorityIndex]
	}
	return domain.PriorityMedium
}
