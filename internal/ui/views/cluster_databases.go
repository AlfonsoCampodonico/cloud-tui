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
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
)

type clusterDBsLoadedMsg struct {
	dbs  []model.Database
	meta *api.Meta
}

type clusterDBDeletedMsg struct{}

// ClusterDatabasesView displays databases within a cluster.
type ClusterDatabasesView struct {
	client  *api.Client
	cluster model.DatabaseCluster
	table   table.Model
	spinner spinner.Model
	loading bool
	dbs     []model.Database
	width   int
	height  int
	confirm components.Confirm
}

// NewClusterDatabasesView creates a new view for databases in a cluster.
func NewClusterDatabasesView(client *api.Client, cluster model.DatabaseCluster) *ClusterDatabasesView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &ClusterDatabasesView{
		client:  client,
		cluster: cluster,
		spinner: s,
		loading: true,
	}
}

func (v *ClusterDatabasesView) Title() string { return v.cluster.Name + " Databases" }

func (v *ClusterDatabasesView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchDatabases())
}

func (v *ClusterDatabasesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.deleteDatabase(msg.Tag)
			}
			return v, nil
		}
		return v, nil
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.deleteDatabase(msg.Tag)
		}
		return v, nil

	case clusterDBsLoadedMsg:
		v.loading = false
		v.dbs = msg.dbs
		v.rebuildTable()
		return v, nil

	case clusterDBDeletedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Database deleted"} },
			v.fetchDatabases(),
		)

	case shared.RefreshMsg:
		return v, v.fetchDatabases()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.dbs) {
				db := v.dbs[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: db.Name,
						Fields: []shared.DetailField{
							{Key: "ID", Value: db.ID},
							{Key: "Name", Value: db.Name},
							{Key: "Status", Value: db.Status},
							{Key: "Cluster", Value: v.cluster.Name},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("x"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.dbs) {
				db := v.dbs[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Delete database %q?", db.Name),
					db.ID,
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

func (v *ClusterDatabasesView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading databases...", v.spinner.View())
	}
	if len(v.dbs) == 0 {
		return "\n  No databases found in this cluster."
	}
	return v.table.View()
}

func (v *ClusterDatabasesView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "detail"},
		{Key: "x", Desc: "delete"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *ClusterDatabasesView) fetchDatabases() tea.Cmd {
	return func() tea.Msg {
		dbs, meta, err := v.client.ListClusterDatabases(context.Background(), v.cluster.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return clusterDBsLoadedMsg{dbs: dbs, meta: meta}
	}
}

func (v *ClusterDatabasesView) deleteDatabase(id string) tea.Cmd {
	return func() tea.Msg {
		err := v.client.DeleteClusterDatabase(context.Background(), v.cluster.ID, id)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return clusterDBDeletedMsg{}
	}
}

func (v *ClusterDatabasesView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Status", Width: 16},
	}

	rows := make([]table.Row, len(v.dbs))
	for i, db := range v.dbs {
		status := dash(db.Status)
		if db.Status != "" {
			status = plainStatusDot(db.Status) + " " + db.Status
		}
		rows[i] = table.Row{
			truncate(dash(db.Name), 30),
			truncate(status, 16),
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

func (v *ClusterDatabasesView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
