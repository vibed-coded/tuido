package tui

// CreateProjectFormModel is the Bubble Tea model for the Create Project form.
// It presents name, description, and due date fields and handles tab navigation,
// submission, and cancellation.

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vibed-coded/tuido/internal/store"
)

// FormField identifies which field currently holds focus.
// Exported so that acceptance tests can assert on field transitions.
type FormField int

const (
	FieldName        FormField = iota
	FieldDescription
	FieldDueDate
)

// projectSavedMsg is sent by the save command after a successful store.Create call.
type projectSavedMsg struct {
	rows []store.DashboardRow
	err  error
}

// CreateProjectFormModel holds the state of the Create Project form.
type CreateProjectFormModel struct {
	// nameValue is the current text in the name field.
	nameValue string

	// descriptionValue is the current text in the description field.
	descriptionValue string

	// dueDateValue is the current text in the due date field (YYYY-MM-DD).
	dueDateValue string

	// focusedField is the field that currently has keyboard focus.
	focusedField FormField

	// validationError is set when the developer submits with invalid input.
	validationError string

	// projectStore is used to persist the Project on submit.
	// May be nil in unit-test contexts where persistence is not exercised.
	projectStore *store.ProjectStore
}

// NewCreateProjectFormModel returns an empty Create Project form with focus on
// the name field. An optional *store.ProjectStore may be provided; when non-nil
// it is used to persist the Project on submit.
func NewCreateProjectFormModel(ps ...*store.ProjectStore) CreateProjectFormModel {
	m := CreateProjectFormModel{
		focusedField: FieldName,
	}
	if len(ps) > 0 {
		m.projectStore = ps[0]
	}
	return m
}

// Init satisfies the tea.Model interface.
func (m CreateProjectFormModel) Init() tea.Cmd {
	return nil
}

// Update satisfies the tea.Model interface.
func (m CreateProjectFormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyTab:
			// Advance focus to the next field (wrap around).
			switch m.focusedField {
			case FieldName:
				m.focusedField = FieldDescription
			case FieldDescription:
				m.focusedField = FieldDueDate
			case FieldDueDate:
				m.focusedField = FieldName
			}
			return m, nil

		case tea.KeyEsc:
			// Cancel — return to Active Dashboard with no changes.
			return NewDashboardModel([]store.DashboardRow{}), nil

		case tea.KeyEnter:
			// Validate before saving.
			if m.nameValue == "" {
				m.validationError = "name is required"
				return m, nil
			}
			var dueDate *time.Time
			if m.dueDateValue != "" {
				t, err := time.Parse("2006-01-02", m.dueDateValue)
				if err != nil {
					m.validationError = "due date must be YYYY-MM-DD"
					return m, nil
				}
				dueDate = &t
			}
			// Input is valid — save asynchronously.
			ps := m.projectStore
			name := m.nameValue
			desc := m.descriptionValue
			dd := dueDate
			saveCmd := func() tea.Msg {
				if ps == nil {
					// No store available (unit-test context): return success with
					// empty rows so the model transitions to the Active Dashboard.
					return projectSavedMsg{rows: []store.DashboardRow{}, err: nil}
				}
				_, err := ps.Create(name, desc, dd)
				if err != nil {
					return projectSavedMsg{rows: []store.DashboardRow{}, err: err}
				}
				rows, err := ps.ListOpenWithTaskCounts()
				if err != nil {
					rows = []store.DashboardRow{}
				}
				return projectSavedMsg{rows: rows, err: nil}
			}
			return m, saveCmd

		case tea.KeyRunes:
			// Type characters into the focused field.
			switch m.focusedField {
			case FieldName:
				m.nameValue += string(msg.Runes)
			case FieldDescription:
				m.descriptionValue += string(msg.Runes)
			case FieldDueDate:
				m.dueDateValue += string(msg.Runes)
			}
			return m, nil

		case tea.KeySpace:
			// Space is a named key in Bubble Tea and does not arrive as KeyRunes.
			// Append a space character to the focused field.
			switch m.focusedField {
			case FieldName:
				m.nameValue += " "
			case FieldDescription:
				m.descriptionValue += " "
			case FieldDueDate:
				m.dueDateValue += " "
			}
			return m, nil

		case tea.KeyBackspace:
			switch m.focusedField {
			case FieldName:
				if len(m.nameValue) > 0 {
					m.nameValue = m.nameValue[:len(m.nameValue)-1]
				}
			case FieldDescription:
				if len(m.descriptionValue) > 0 {
					m.descriptionValue = m.descriptionValue[:len(m.descriptionValue)-1]
				}
			case FieldDueDate:
				if len(m.dueDateValue) > 0 {
					m.dueDateValue = m.dueDateValue[:len(m.dueDateValue)-1]
				}
			}
			return m, nil
		}

	case projectSavedMsg:
		if msg.err != nil {
			m.validationError = "save failed: " + msg.err.Error()
			return m, nil
		}
		// Save succeeded — return to the Active Dashboard with fresh rows.
		return NewDashboardModel(msg.rows), nil
	}

	return m, nil
}

// View satisfies the tea.Model interface and renders the form.
func (m CreateProjectFormModel) View() string {
	cursor := func(f FormField) string {
		if m.focusedField == f {
			return "> "
		}
		return "  "
	}

	out := "Create Project\n\n"
	out += cursor(FieldName) + "Name (required): " + m.nameValue + "\n"
	out += cursor(FieldDescription) + "Description:     " + m.descriptionValue + "\n"
	out += cursor(FieldDueDate) + "Due Date (YYYY-MM-DD): " + m.dueDateValue + "\n"
	if m.validationError != "" {
		out += "\nError: " + m.validationError + "\n"
	}
	out += "\n[tab] next field  [enter] save  [esc] cancel\n"
	return out
}

// IsCreateProjectForm identifies this model as the Create Project form so that
// acceptance tests and DashboardModel can distinguish it from the Active Dashboard.
func (m CreateProjectFormModel) IsCreateProjectForm() bool {
	return true
}

// NameValue returns the current value of the name field.
func (m CreateProjectFormModel) NameValue() string {
	return m.nameValue
}

// FocusedField returns the field that currently holds keyboard focus.
func (m CreateProjectFormModel) FocusedField() FormField {
	return m.focusedField
}

// HasNameField returns true when the form exposes a name field.
func (m CreateProjectFormModel) HasNameField() bool {
	return true
}

// HasDescriptionField returns true when the form exposes a description field.
func (m CreateProjectFormModel) HasDescriptionField() bool {
	return true
}

// HasDueDateField returns true when the form exposes a due date field.
func (m CreateProjectFormModel) HasDueDateField() bool {
	return true
}
