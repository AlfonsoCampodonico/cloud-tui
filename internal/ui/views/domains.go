package views

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/model"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
)

type domainsLoadedMsg struct {
	domains []model.Domain
	meta    *api.Meta
}

// DomainsView displays a table of domains for an environment.
type DomainsView struct {
	client  *api.Client
	env     model.Environment
	table   table.Model
	spinner spinner.Model
	loading bool
	domains []model.Domain
	width   int
	height  int
}

// NewDomainsView creates a new domains list view.
func NewDomainsView(client *api.Client, env model.Environment) *DomainsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &DomainsView{
		client:  client,
		env:     env,
		spinner: s,
		loading: true,
	}
}

func (v *DomainsView) Title() string { return v.env.Name + " Domains" }

func (v *DomainsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchDomains())
}

func (v *DomainsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case domainsLoadedMsg:
		v.loading = false
		v.domains = msg.domains
		v.rebuildTable()
		return v, nil

	case shared.RefreshMsg:
		return v, v.fetchDomains()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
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

func (v *DomainsView) View() string {
	if v.loading {
		return fmt.Sprintf("\n  %s Loading domains...", v.spinner.View())
	}
	if len(v.domains) == 0 {
		return "\n  No domains found."
	}
	return v.table.View()
}

// Hints returns keybinding hints for the status bar.
func (v *DomainsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *DomainsView) fetchDomains() tea.Cmd {
	return func() tea.Msg {
		domains, meta, err := v.client.ListDomains(context.Background(), v.env.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return domainsLoadedMsg{domains: domains, meta: meta}
	}
}

func (v *DomainsView) rebuildTable() {
	columns := []table.Column{
		{Title: "Domain", Width: 40},
		{Title: "Status", Width: 15},
		{Title: "Certificate", Width: 15},
	}

	rows := make([]table.Row, len(v.domains))
	for i, d := range v.domains {
		rows[i] = table.Row{
			truncate(dash(d.Domain), 40),
			truncate(dash(d.Status), 15),
			truncate(dash(d.CertificateStatus), 15),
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

func (v *DomainsView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
