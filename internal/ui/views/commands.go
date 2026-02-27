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
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
)

type commandsLoadedMsg struct {
	commands []model.Command
	meta     *api.Meta
}

type commandCreatedMsg struct {
	command model.Command
}

// CommandsView displays a table of commands for an environment.
type CommandsView struct {
	client   *api.Client
	env      model.Environment
	table    table.Model
	spinner  spinner.Model
	loading  bool
	commands []model.Command
	width    int
	height   int
	input    textinput.Model
	inputOn  bool
}

// NewCommandsView creates a new commands list view.
func NewCommandsView(client *api.Client, env model.Environment) *CommandsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	ti := textinput.New()
	ti.Placeholder = "php artisan ..."
	ti.CharLimit = 200
	ti.Width = 60

	return &CommandsView{
		client:  client,
		env:     env,
		spinner: s,
		loading: true,
		input:   ti,
	}
}

func (v *CommandsView) Title() string { return v.env.Name + " Commands" }

func (v *CommandsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchCommands())
}

func (v *CommandsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle text input mode
	if v.inputOn {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				cmd := v.input.Value()
				if cmd != "" {
					v.inputOn = false
					v.input.Reset()
					return v, v.createCommand(cmd)
				}
			case "esc":
				v.inputOn = false
				v.input.Reset()
				return v, nil
			}
		}
		var cmd tea.Cmd
		v.input, cmd = v.input.Update(msg)
		return v, cmd
	}

	switch msg := msg.(type) {
	case commandsLoadedMsg:
		v.loading = false
		v.commands = msg.commands
		v.rebuildTable()
		return v, nil

	case commandCreatedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Command started"} },
			v.fetchCommands(),
		)

	case shared.RefreshMsg:
		return v, v.fetchCommands()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("n"))):
			v.inputOn = true
			v.input.Focus()
			return v, textinput.Blink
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

func (v *CommandsView) View() string {
	if v.inputOn {
		prompt := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2D20")).
			Bold(true).
			Render("Run command: ")
		return fmt.Sprintf("\n  %s%s\n\n  Press enter to execute, esc to cancel", prompt, v.input.View())
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading commands...", v.spinner.View())
	}
	if len(v.commands) == 0 {
		return "\n  No commands found. Press 'n' to run a new command."
	}
	return v.table.View()
}

// Hints returns keybinding hints for the status bar.
func (v *CommandsView) Hints() []components.KeyHint {
	if v.inputOn {
		return []components.KeyHint{
			{Key: "enter", Desc: "execute"},
			{Key: "esc", Desc: "cancel"},
		}
	}
	return []components.KeyHint{
		{Key: "n", Desc: "new command"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *CommandsView) fetchCommands() tea.Cmd {
	return func() tea.Msg {
		commands, meta, err := v.client.ListCommands(context.Background(), v.env.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return commandsLoadedMsg{commands: commands, meta: meta}
	}
}

func (v *CommandsView) createCommand(cmd string) tea.Cmd {
	return func() tea.Msg {
		command, err := v.client.CreateCommand(context.Background(), v.env.ID, cmd)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return commandCreatedMsg{command: command}
	}
}

func (v *CommandsView) rebuildTable() {
	columns := []table.Column{
		{Title: "Command", Width: 40},
		{Title: "Status", Width: 12},
		{Title: "User", Width: 20},
		{Title: "Created", Width: 14},
	}

	rows := make([]table.Row, len(v.commands))
	for i, c := range v.commands {
		rows[i] = table.Row{
			truncate(dash(c.Command), 40),
			truncate(dash(c.Status), 12),
			truncate(dash(c.User), 20),
			truncate(dash(formatTime(c.CreatedAt)), 14),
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

func (v *CommandsView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
