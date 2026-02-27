package views

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/model"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
)

type variablesLoadedMsg struct {
	vars []model.EnvironmentVariable
	meta *api.Meta
}

type variableCreatedMsg struct{}
type variableUpdatedMsg struct{}
type variableDeletedMsg struct{}

// inputMode tracks which input state we're in.
type inputMode int

const (
	inputNone inputMode = iota
	inputCreateKey
	inputCreateValue
	inputEditValue
)

// VariablesView displays a table of environment variables with CRUD support.
type VariablesView struct {
	client  *api.Client
	env     model.Environment
	table   table.Model
	spinner spinner.Model
	loading bool
	vars    []model.EnvironmentVariable
	width   int
	height  int

	mode    inputMode
	keyIn   textinput.Model
	valueIn textinput.Model
	editID  string
	confirm components.Confirm
}

// NewVariablesView creates a new environment variables view.
func NewVariablesView(client *api.Client, env model.Environment) *VariablesView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	ki := textinput.New()
	ki.Placeholder = "VAR_NAME"
	ki.CharLimit = 100
	ki.Width = 40

	vi := textinput.New()
	vi.Placeholder = "value"
	vi.CharLimit = 500
	vi.Width = 60

	return &VariablesView{
		client:  client,
		env:     env,
		spinner: s,
		loading: true,
		keyIn:   ki,
		valueIn: vi,
	}
}

func (v *VariablesView) Title() string { return v.env.Name + " Variables" }

func (v *VariablesView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchVariables())
}

func (v *VariablesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle confirm dialog
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.deleteVariable(msg.Tag)
			}
			return v, nil
		}
		return v, nil
	}

	// Handle text input modes
	if v.mode != inputNone {
		return v.updateInput(msg)
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.deleteVariable(msg.Tag)
		}
		return v, nil

	case variablesLoadedMsg:
		v.loading = false
		v.vars = msg.vars
		v.rebuildTable()
		return v, nil

	case variableCreatedMsg, variableUpdatedMsg, variableDeletedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Variable updated"} },
			v.fetchVariables(),
		)

	case shared.RefreshMsg:
		return v, v.fetchVariables()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("n"))):
			v.mode = inputCreateKey
			v.keyIn.Reset()
			v.valueIn.Reset()
			v.keyIn.Focus()
			return v, textinput.Blink
		case key.Matches(msg, key.NewBinding(key.WithKeys("e"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.vars) {
				ev := v.vars[idx]
				v.mode = inputEditValue
				v.editID = ev.ID
				v.valueIn.Reset()
				v.valueIn.SetValue(ev.Value)
				v.valueIn.Focus()
				return v, textinput.Blink
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("x"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.vars) {
				ev := v.vars[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Delete variable %q?", ev.Key),
					ev.ID,
				)
				return v, nil
			}
		}
		var cmd tea.Cmd
		v.table, cmd = v.table.Update(msg)
		return v, cmd

	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height
		v.rebuildTable()
		return v, nil
	}

	if v.loading {
		var cmd tea.Cmd
		v.spinner, cmd = v.spinner.Update(msg)
		return v, cmd
	}

	var cmd tea.Cmd
	v.table, cmd = v.table.Update(msg)
	return v, cmd
}

func (v *VariablesView) updateInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			v.mode = inputNone
			v.keyIn.Reset()
			v.valueIn.Reset()
			return v, nil
		case "enter":
			switch v.mode {
			case inputCreateKey:
				if v.keyIn.Value() != "" {
					v.mode = inputCreateValue
					v.valueIn.Focus()
					return v, textinput.Blink
				}
			case inputCreateValue:
				k := v.keyIn.Value()
				val := v.valueIn.Value()
				if k != "" {
					v.mode = inputNone
					v.keyIn.Reset()
					v.valueIn.Reset()
					return v, v.createVariable(k, val)
				}
			case inputEditValue:
				val := v.valueIn.Value()
				id := v.editID
				v.mode = inputNone
				v.valueIn.Reset()
				return v, v.updateVariable(id, val)
			}
		case "tab":
			if v.mode == inputCreateKey {
				v.mode = inputCreateValue
				v.valueIn.Focus()
				return v, textinput.Blink
			}
		}
	}

	// Forward to the active input
	var cmd tea.Cmd
	switch v.mode {
	case inputCreateKey:
		v.keyIn, cmd = v.keyIn.Update(msg)
	case inputCreateValue, inputEditValue:
		v.valueIn, cmd = v.valueIn.Update(msg)
	}
	return v, cmd
}

func (v *VariablesView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}

	prompt := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF2D20")).
		Bold(true)

	switch v.mode {
	case inputCreateKey:
		return fmt.Sprintf("\n  %s%s\n\n  Enter key name, then press enter for value (esc to cancel)",
			prompt.Render("Key: "), v.keyIn.View())
	case inputCreateValue:
		return fmt.Sprintf("\n  Key:   %s\n  %s%s\n\n  Press enter to save (esc to cancel)",
			v.keyIn.Value(), prompt.Render("Value: "), v.valueIn.View())
	case inputEditValue:
		return fmt.Sprintf("\n  %s%s\n\n  Press enter to save (esc to cancel)",
			prompt.Render("New value: "), v.valueIn.View())
	}

	if v.loading {
		return fmt.Sprintf("\n  %s Loading variables...", v.spinner.View())
	}
	if len(v.vars) == 0 {
		return "\n  No environment variables found. Press 'n' to create one."
	}
	return v.table.View()
}

// Hints returns keybinding hints for the status bar.
func (v *VariablesView) Hints() []components.KeyHint {
	if v.mode != inputNone {
		return []components.KeyHint{
			{Key: "enter", Desc: "confirm"},
			{Key: "tab", Desc: "next field"},
			{Key: "esc", Desc: "cancel"},
		}
	}
	return []components.KeyHint{
		{Key: "n", Desc: "new var"},
		{Key: "e", Desc: "edit"},
		{Key: "x", Desc: "delete"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *VariablesView) fetchVariables() tea.Cmd {
	return func() tea.Msg {
		vars, meta, err := v.client.ListEnvironmentVariables(context.Background(), v.env.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return variablesLoadedMsg{vars: vars, meta: meta}
	}
}

func (v *VariablesView) createVariable(k, val string) tea.Cmd {
	return func() tea.Msg {
		_, err := v.client.CreateEnvironmentVariable(context.Background(), v.env.ID, k, val)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return variableCreatedMsg{}
	}
}

func (v *VariablesView) updateVariable(id, val string) tea.Cmd {
	return func() tea.Msg {
		_, err := v.client.UpdateEnvironmentVariable(context.Background(), id, val)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return variableUpdatedMsg{}
	}
}

func (v *VariablesView) deleteVariable(id string) tea.Cmd {
	return func() tea.Msg {
		err := v.client.DeleteEnvironmentVariable(context.Background(), id)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return variableDeletedMsg{}
	}
}

func (v *VariablesView) rebuildTable() {
	columns := []table.Column{
		{Title: "Key", Width: 30},
		{Title: "Value", Width: 50},
	}

	rows := make([]table.Row, len(v.vars))
	for i, ev := range v.vars {
		rows[i] = table.Row{
			truncate(dash(ev.Key), 30),
			truncate(dash(ev.Value), 50),
		}
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(v.tableHeight()),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#27272a")).
		BorderBottom(true).
		Bold(true).
		Foreground(lipgloss.Color("#a1a1aa"))
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#f5f5f6")).
		Background(lipgloss.Color("#27272a")).
		Bold(true)
	t.SetStyles(s)

	v.table = t
}

func (v *VariablesView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
