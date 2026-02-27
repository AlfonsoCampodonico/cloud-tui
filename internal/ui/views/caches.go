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

type cachesLoadedMsg struct {
	caches []model.Cache
	meta   *api.Meta
}

type cacheDeletedMsg struct{}

// CachesView displays a table of caches.
type CachesView struct {
	client  *api.Client
	table   table.Model
	spinner spinner.Model
	loading bool
	caches  []model.Cache
	width   int
	height  int
	confirm components.Confirm
}

// NewCachesView creates a new caches list view.
func NewCachesView(client *api.Client) *CachesView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &CachesView{
		client:  client,
		spinner: s,
		loading: true,
	}
}

func (v *CachesView) Title() string { return "Caches" }

func (v *CachesView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchCaches())
}

func (v *CachesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.deleteCache(msg.Tag)
			}
			return v, nil
		}
		return v, nil
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.deleteCache(msg.Tag)
		}
		return v, nil

	case cachesLoadedMsg:
		v.loading = false
		v.caches = msg.caches
		v.rebuildTable()
		return v, nil

	case cacheDeletedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Cache deleted"} },
			v.fetchCaches(),
		)

	case shared.RefreshMsg:
		return v, v.fetchCaches()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.caches) {
				c := v.caches[idx]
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
							{Key: "Size", Value: c.Size},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("x"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.caches) {
				c := v.caches[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Delete cache %q?", c.Name),
					c.ID,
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

func (v *CachesView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading caches...", v.spinner.View())
	}
	if len(v.caches) == 0 {
		return "\n  No caches found."
	}
	return v.table.View()
}

func (v *CachesView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "detail"},
		{Key: "x", Desc: "delete"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *CachesView) fetchCaches() tea.Cmd {
	return func() tea.Msg {
		caches, meta, err := v.client.ListCaches(context.Background(), 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return cachesLoadedMsg{caches: caches, meta: meta}
	}
}

func (v *CachesView) deleteCache(id string) tea.Cmd {
	return func() tea.Msg {
		err := v.client.DeleteCache(context.Background(), id)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return cacheDeletedMsg{}
	}
}

func (v *CachesView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 24},
		{Title: "Type", Width: 10},
		{Title: "Version", Width: 8},
		{Title: "Region", Width: 14},
		{Title: "Status", Width: 14},
		{Title: "Size", Width: 10},
	}

	rows := make([]table.Row, len(v.caches))
	for i, c := range v.caches {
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
			truncate(dash(c.Size), 10),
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

func (v *CachesView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
