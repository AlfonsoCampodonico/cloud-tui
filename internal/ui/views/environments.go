package views

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/model"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
)

type environmentsLoadedMsg struct {
	envs []model.Environment
	meta *api.Meta
}

type envLogsLoadedMsg struct {
	title string
	logs  []string
}

// EnvironmentsView displays a table of environments for an application.
type EnvironmentsView struct {
	client  *api.Client
	app     model.Application
	table   table.Model
	spinner spinner.Model
	loading bool
	envs    []model.Environment
	width   int
	height  int
	confirm components.Confirm
}

// NewEnvironmentsView creates a new environments list view.
func NewEnvironmentsView(client *api.Client, app model.Application) *EnvironmentsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &EnvironmentsView{
		client:  client,
		app:     app,
		spinner: s,
		loading: true,
	}
}

func (v *EnvironmentsView) Title() string { return v.app.Name }

func (v *EnvironmentsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchEnvironments())
}

func (v *EnvironmentsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle confirm dialog first
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.executeAction(msg.Tag)
			}
			return v, nil
		}
		return v, nil
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.executeAction(msg.Tag)
		}
		return v, nil

	case environmentsLoadedMsg:
		v.loading = false
		v.envs = msg.envs
		v.rebuildTable()
		return v, nil

	case envLogsLoadedMsg:
		return v, func() tea.Msg {
			return shared.NavigateToLogsMsg{Title: msg.title, Logs: msg.logs}
		}

	case shared.RefreshMsg:
		return v, v.fetchEnvironments()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				return v, func() tea.Msg {
					return shared.NavigateToDeploymentsMsg{Env: v.envs[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("s"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				env := v.envs[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Start environment %q?", env.Name),
					"start:"+env.ID,
				)
				return v, nil
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("S"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				env := v.envs[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Stop environment %q?", env.Name),
					"stop:"+env.ID,
				)
				return v, nil
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("l"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				env := v.envs[idx]
				return v, v.fetchLogs(env)
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("D"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				return v, func() tea.Msg {
					return shared.NavigateToDomainsMsg{Env: v.envs[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("c"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				return v, func() tea.Msg {
					return shared.NavigateToCommandsMsg{Env: v.envs[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("v"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				return v, func() tea.Msg {
					return shared.NavigateToVariablesMsg{Env: v.envs[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("d"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.envs) {
				env := v.envs[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: env.Name,
						Fields: []shared.DetailField{
							{Key: "ID", Value: env.ID},
							{Key: "Name", Value: env.Name},
							{Key: "Status", Value: string(env.Status)},
							{Key: "PHP", Value: env.PHPVersion},
							{Key: "Node", Value: env.NodeVersion},
							{Key: "Build Command", Value: env.BuildCommand},
							{Key: "Deploy Command", Value: env.DeployCommand},
							{Key: "Uses Octane", Value: fmt.Sprintf("%v", env.UsesOctane)},
							{Key: "Vanity Domain", Value: env.VanityDomain},
						},
					}
				}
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

func (v *EnvironmentsView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading environments...", v.spinner.View())
	}
	if len(v.envs) == 0 {
		return "\n  No environments found."
	}
	return v.table.View()
}

// Hints returns keybinding hints for the status bar.
func (v *EnvironmentsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "deployments"},
		{Key: "s", Desc: "start"},
		{Key: "S", Desc: "stop"},
		{Key: "l", Desc: "logs"},
		{Key: "D", Desc: "domains"},
		{Key: "c", Desc: "commands"},
		{Key: "v", Desc: "variables"},
		{Key: "d", Desc: "detail"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *EnvironmentsView) fetchEnvironments() tea.Cmd {
	return func() tea.Msg {
		envs, meta, err := v.client.ListEnvironments(context.Background(), v.app.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return environmentsLoadedMsg{envs: envs, meta: meta}
	}
}

func (v *EnvironmentsView) fetchLogs(env model.Environment) tea.Cmd {
	return func() tea.Msg {
		logs, err := v.client.GetEnvironmentLogs(context.Background(), env.ID)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return envLogsLoadedMsg{title: env.Name + " Logs", logs: logs}
	}
}

func (v *EnvironmentsView) executeAction(tag string) tea.Cmd {
	return func() tea.Msg {
		// Parse tag: "start:<id>" or "stop:<id>"
		action := tag[:4]
		id := tag[5:]
		var err error
		if action == "star" {
			err = v.client.StartEnvironment(context.Background(), id)
		} else {
			err = v.client.StopEnvironment(context.Background(), id)
		}
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return shared.ShowSuccessMsg{Message: "Environment action triggered successfully"}
	}
}

func (v *EnvironmentsView) rebuildTable() {
	nameW := 20
	statusW := 14
	phpW := 6
	nodeW := 6
	vanityW := 40
	if v.width > 0 {
		vanityW = v.width - nameW - statusW - phpW - nodeW - 6
		if vanityW < 20 {
			vanityW = 20
		}
	}

	columns := []table.Column{
		{Title: "Name", Width: nameW},
		{Title: "Status", Width: statusW},
		{Title: "PHP", Width: phpW},
		{Title: "Node", Width: nodeW},
		{Title: "Vanity Domain", Width: vanityW},
	}

	rows := make([]table.Row, len(v.envs))
	for i, env := range v.envs {
		status := string(env.Status)
		if status == "" {
			status = "-"
		} else {
			status = plainStatusDot(status) + " " + status
		}
		rows[i] = table.Row{
			truncate(env.Name, nameW),
			truncate(status, statusW),
			truncate(dash(env.PHPVersion), phpW),
			truncate(dash(env.NodeVersion), nodeW),
			truncate(dash(env.VanityDomain), vanityW),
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

func (v *EnvironmentsView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
