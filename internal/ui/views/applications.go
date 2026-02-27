package views

import (
	"context"
	"fmt"
	"strings"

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

type dashboardLoadedMsg struct {
	apps      []model.Application
	databases []model.DatabaseCluster
	caches    []model.Cache
	buckets   []model.Bucket
}

// ApplicationsView displays a dashboard with apps table and resource cards.
type ApplicationsView struct {
	client    *api.Client
	table     table.Model
	spinner   spinner.Model
	loading   bool
	apps      []model.Application
	databases []model.DatabaseCluster
	caches    []model.Cache
	buckets   []model.Bucket
	width     int
	height    int
}

// NewApplicationsView creates a new applications dashboard view.
func NewApplicationsView(client *api.Client) *ApplicationsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &ApplicationsView{
		client:  client,
		spinner: s,
		loading: true,
	}
}

func (v *ApplicationsView) Title() string { return "Dashboard" }

func (v *ApplicationsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchDashboard())
}

func (v *ApplicationsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dashboardLoadedMsg:
		v.loading = false
		v.apps = msg.apps
		v.databases = msg.databases
		v.caches = msg.caches
		v.buckets = msg.buckets
		v.rebuildTable()
		return v, nil

	case shared.RefreshMsg:
		return v, v.fetchDashboard()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.apps) {
				return v, func() tea.Msg {
					return shared.NavigateToEnvironmentsMsg{App: v.apps[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("d"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.apps) {
				app := v.apps[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: app.Name,
						Fields: []shared.DetailField{
							{Key: "ID", Value: app.ID},
							{Key: "Name", Value: app.Name},
							{Key: "Slug", Value: app.Slug},
							{Key: "Region", Value: app.Region},
							{Key: "Created", Value: app.CreatedAt},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("b"))):
			return v, func() tea.Msg { return shared.NavigateToDatabasesMsg{} }
		case key.Matches(msg, key.NewBinding(key.WithKeys("C"))):
			return v, func() tea.Msg { return shared.NavigateToCachesMsg{} }
		case key.Matches(msg, key.NewBinding(key.WithKeys("o"))):
			return v, func() tea.Msg { return shared.NavigateToBucketsMsg{} }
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

func (v *ApplicationsView) View() string {
	if v.loading {
		return fmt.Sprintf("\n  %s Loading dashboard...", v.spinner.View())
	}

	var sections []string

	// Applications table
	if len(v.apps) == 0 {
		sections = append(sections, "  No applications found.")
	} else {
		sections = append(sections, v.table.View())
	}

	// Resource cards
	cards := v.renderResourceCards()
	if cards != "" {
		sections = append(sections, cards)
	}

	return strings.Join(sections, "\n\n")
}

// Hints returns keybinding hints for the status bar.
func (v *ApplicationsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "environments"},
		{Key: "d", Desc: "detail"},
		{Key: "b", Desc: "databases"},
		{Key: "C", Desc: "caches"},
		{Key: "o", Desc: "storage"},
		{Key: "R", Desc: "refresh"},
		{Key: "ctrl+c", Desc: "quit"},
	}
}

func (v *ApplicationsView) fetchDashboard() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		apps, _, _ := v.client.ListApplications(ctx, 1)
		databases, _, _ := v.client.ListDatabaseClusters(ctx, 1)
		caches, _, _ := v.client.ListCaches(ctx, 1)
		buckets, _, _ := v.client.ListBuckets(ctx, 1)
		return dashboardLoadedMsg{
			apps:      apps,
			databases: databases,
			caches:    caches,
			buckets:   buckets,
		}
	}
}

func (v *ApplicationsView) renderResourceCards() string {
	cardWidth := 28
	if v.width > 0 {
		w := (v.width - 8) / 3
		if w > 20 {
			cardWidth = w
		}
	}

	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#27272a")).
		Padding(0, 1).
		Width(cardWidth)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF2D20"))

	countStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#a1a1aa"))

	itemStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#d4d4d8"))

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#52525b")).
		Italic(true)

	// Database card
	dbLines := []string{
		titleStyle.Render("Databases"),
		countStyle.Render(fmt.Sprintf("%d total", len(v.databases))),
	}
	for i, db := range v.databases {
		if i >= 3 {
			break
		}
		dbLines = append(dbLines, itemStyle.Render(
			statusDot(db.Status)+" "+truncate(db.Name, cardWidth-6)+" "+db.Type,
		))
	}
	dbLines = append(dbLines, hintStyle.Render("[b] manage"))

	// Cache card
	cacheLines := []string{
		titleStyle.Render("Caches"),
		countStyle.Render(fmt.Sprintf("%d total", len(v.caches))),
	}
	for i, c := range v.caches {
		if i >= 3 {
			break
		}
		cacheLines = append(cacheLines, itemStyle.Render(
			statusDot(c.Status)+" "+truncate(c.Name, cardWidth-6)+" "+c.Type,
		))
	}
	cacheLines = append(cacheLines, hintStyle.Render("[C] manage"))

	// Storage card
	storageLines := []string{
		titleStyle.Render("Storage"),
		countStyle.Render(fmt.Sprintf("%d total", len(v.buckets))),
	}
	for i, b := range v.buckets {
		if i >= 3 {
			break
		}
		storageLines = append(storageLines, itemStyle.Render(
			statusDot(b.Status)+" "+truncate(b.Name, cardWidth-6),
		))
	}
	storageLines = append(storageLines, hintStyle.Render("[o] manage"))

	dbCard := cardStyle.Render(strings.Join(dbLines, "\n"))
	cacheCard := cardStyle.Render(strings.Join(cacheLines, "\n"))
	storageCard := cardStyle.Render(strings.Join(storageLines, "\n"))

	return lipgloss.JoinHorizontal(lipgloss.Top, "  "+dbCard, " "+cacheCard, " "+storageCard)
}

func (v *ApplicationsView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 25},
		{Title: "Region", Width: 18},
		{Title: "Slug", Width: 25},
		{Title: "Created", Width: 20},
	}

	rows := make([]table.Row, len(v.apps))
	for i, app := range v.apps {
		rows[i] = table.Row{
			truncate(dash(app.Name), 25),
			truncate(dash(app.Region), 18),
			truncate(dash(app.Slug), 25),
			truncate(dash(formatTime(app.CreatedAt)), 20),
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

func (v *ApplicationsView) tableHeight() int {
	// Leave room for resource cards below the table (about 8 lines for cards + gap)
	h := v.height - 10
	if h < 3 {
		h = 3
	}
	return h
}
