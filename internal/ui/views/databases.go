package views

import (
	"context"
	"fmt"
	"strconv"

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

type databasesLoadedMsg struct {
	clusters []model.DatabaseCluster
	meta     *api.Meta
}

type databaseDeletedMsg struct{}
type databaseSnapshotMsg struct{}

// DatabasesView displays a table of database clusters.
type DatabasesView struct {
	client   *api.Client
	table    table.Model
	spinner  spinner.Model
	loading  bool
	clusters []model.DatabaseCluster
	width    int
	height   int
	confirm  components.Confirm
}

// NewDatabasesView creates a new database clusters list view.
func NewDatabasesView(client *api.Client) *DatabasesView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &DatabasesView{
		client:  client,
		spinner: s,
		loading: true,
	}
}

func (v *DatabasesView) Title() string { return "Databases" }

func (v *DatabasesView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchDatabases())
}

func (v *DatabasesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	case databasesLoadedMsg:
		v.loading = false
		v.clusters = msg.clusters
		v.rebuildTable()
		return v, nil

	case databaseDeletedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Database cluster deleted"} },
			v.fetchDatabases(),
		)

	case databaseSnapshotMsg:
		return v, func() tea.Msg { return shared.ShowSuccessMsg{Message: "Snapshot created"} }

	case shared.RefreshMsg:
		return v, v.fetchDatabases()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.clusters) {
				c := v.clusters[idx]
				return v, func() tea.Msg {
					return shared.NavigateToClusterDatabasesMsg{Cluster: c}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("d"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.clusters) {
				c := v.clusters[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: c.Name,
						Fields: []shared.DetailField{
							{Key: "ID", Value: c.ID},
							{Key: "Name", Value: c.Name},
							{Key: "Type", Value: c.Type},
							{Key: "Version", Value: c.Version},
							{Key: "Region", Value: c.Region},
							{Key: "Status", Value: c.Status},
							{Key: "Storage", Value: fmt.Sprintf("%d GB", c.Storage)},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("x"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.clusters) {
				c := v.clusters[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Delete database cluster %q?", c.Name),
					"delete:"+c.ID,
				)
				return v, nil
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("s"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.clusters) {
				c := v.clusters[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Create snapshot for %q?", c.Name),
					"snapshot:"+c.ID,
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

func (v *DatabasesView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading databases...", v.spinner.View())
	}
	if len(v.clusters) == 0 {
		return "\n  No database clusters found."
	}
	return v.table.View()
}

func (v *DatabasesView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "databases"},
		{Key: "d", Desc: "detail"},
		{Key: "s", Desc: "snapshot"},
		{Key: "x", Desc: "delete"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *DatabasesView) fetchDatabases() tea.Cmd {
	return func() tea.Msg {
		clusters, meta, err := v.client.ListDatabaseClusters(context.Background(), 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return databasesLoadedMsg{clusters: clusters, meta: meta}
	}
}

func (v *DatabasesView) executeAction(tag string) tea.Cmd {
	return func() tea.Msg {
		action := tag[:6]
		id := tag[7:]
		if action == "delete" {
			err := v.client.DeleteDatabaseCluster(context.Background(), id)
			if err != nil {
				return shared.ShowErrorMsg{Err: err}
			}
			return databaseDeletedMsg{}
		}
		// snapshot
		id = tag[9:]
		err := v.client.CreateDatabaseSnapshot(context.Background(), id)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return databaseSnapshotMsg{}
	}
}

func (v *DatabasesView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 24},
		{Title: "Type", Width: 10},
		{Title: "Version", Width: 8},
		{Title: "Region", Width: 14},
		{Title: "Status", Width: 14},
		{Title: "Storage", Width: 10},
	}

	rows := make([]table.Row, len(v.clusters))
	for i, c := range v.clusters {
		status := dash(c.Status)
		if c.Status != "" {
			status = plainStatusDot(c.Status) + " " + c.Status
		}
		rows[i] = table.Row{
			truncate(dash(c.Name), 24),
			truncate(dash(c.Type), 10),
			truncate(dash(c.Version), 8),
			truncate(dash(c.Region), 14),
			truncate(status, 14),
			truncate(strconv.Itoa(c.Storage)+" GB", 10),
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

func (v *DatabasesView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
