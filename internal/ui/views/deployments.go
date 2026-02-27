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

type deploymentsLoadedMsg struct {
	deploys []model.Deployment
	meta    *api.Meta
}

type deployLogsLoadedMsg struct {
	title string
	logs  []string
}

type deploymentCreatedMsg struct {
	deploy model.Deployment
}

// DeploymentsView displays a table of deployments for an environment.
type DeploymentsView struct {
	client  *api.Client
	env     model.Environment
	table   table.Model
	spinner spinner.Model
	loading bool
	deploys []model.Deployment
	width   int
	height  int
	confirm components.Confirm
}

// NewDeploymentsView creates a new deployments list view.
func NewDeploymentsView(client *api.Client, env model.Environment) *DeploymentsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &DeploymentsView{
		client:  client,
		env:     env,
		spinner: s,
		loading: true,
	}
}

func (v *DeploymentsView) Title() string { return v.env.Name + " Deployments" }

func (v *DeploymentsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchDeployments())
}

func (v *DeploymentsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.createDeployment()
			}
			return v, nil
		}
		return v, nil
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.createDeployment()
		}
		return v, nil

	case deploymentsLoadedMsg:
		v.loading = false
		v.deploys = msg.deploys
		v.rebuildTable()
		return v, nil

	case deploymentCreatedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Deployment triggered"} },
			v.fetchDeployments(),
		)

	case deployLogsLoadedMsg:
		return v, func() tea.Msg {
			return shared.NavigateToLogsMsg{Title: msg.title, Logs: msg.logs}
		}

	case shared.RefreshMsg:
		return v, v.fetchDeployments()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.deploys) {
				d := v.deploys[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: "Deployment " + shortHash(d.CommitHash),
						Fields: []shared.DetailField{
							{Key: "ID", Value: d.ID},
							{Key: "Status", Value: string(d.Status)},
							{Key: "Branch", Value: d.BranchName},
							{Key: "Commit", Value: d.CommitHash},
							{Key: "Message", Value: d.CommitMessage},
							{Key: "Author", Value: d.CommitAuthor},
							{Key: "Failure Reason", Value: d.FailureReason},
							{Key: "Started", Value: d.StartedAt},
							{Key: "Finished", Value: d.FinishedAt},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("n"))):
			v.confirm = components.NewConfirm(
				fmt.Sprintf("Trigger new deployment for %q?", v.env.Name),
				"deploy",
			)
			return v, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("l"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.deploys) {
				d := v.deploys[idx]
				return v, v.fetchLogs(d)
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

func (v *DeploymentsView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading deployments...", v.spinner.View())
	}
	if len(v.deploys) == 0 {
		return "\n  No deployments found."
	}
	return v.table.View()
}

// Hints returns keybinding hints for the status bar.
func (v *DeploymentsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "detail"},
		{Key: "n", Desc: "new deploy"},
		{Key: "l", Desc: "logs"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *DeploymentsView) fetchDeployments() tea.Cmd {
	return func() tea.Msg {
		deploys, meta, err := v.client.ListDeployments(context.Background(), v.env.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return deploymentsLoadedMsg{deploys: deploys, meta: meta}
	}
}

func (v *DeploymentsView) createDeployment() tea.Cmd {
	return func() tea.Msg {
		deploy, err := v.client.CreateDeployment(context.Background(), v.env.ID)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return deploymentCreatedMsg{deploy: deploy}
	}
}

func (v *DeploymentsView) fetchLogs(d model.Deployment) tea.Cmd {
	return func() tea.Msg {
		logs, err := v.client.GetDeploymentLogs(context.Background(), d.ID)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return deployLogsLoadedMsg{
			title: "Deploy " + shortHash(d.CommitHash) + " Logs",
			logs:  logs,
		}
	}
}

func (v *DeploymentsView) rebuildTable() {
	columns := []table.Column{
		{Title: "Status", Width: 12},
		{Title: "Branch", Width: 18},
		{Title: "Commit", Width: 9},
		{Title: "Author", Width: 16},
		{Title: "Message", Width: 30},
		{Title: "Started", Width: 14},
	}

	rows := make([]table.Row, len(v.deploys))
	for i, d := range v.deploys {
		status := string(d.Status)
		if status == "" {
			status = "-"
		} else {
			status = plainStatusDot(status) + " " + status
		}
		rows[i] = table.Row{
			truncate(status, 12),
			truncate(dash(d.BranchName), 18),
			truncate(dash(shortHash(d.CommitHash)), 9),
			truncate(dash(d.CommitAuthor), 16),
			truncate(dash(firstLine(d.CommitMessage)), 30),
			truncate(dash(formatTime(d.StartedAt)), 14),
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

func (v *DeploymentsView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
