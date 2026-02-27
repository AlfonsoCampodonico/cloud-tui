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

type bucketsLoadedMsg struct {
	buckets []model.Bucket
	meta    *api.Meta
}

type bucketDeletedMsg struct{}

// BucketsView displays a table of object storage buckets.
type BucketsView struct {
	client  *api.Client
	table   table.Model
	spinner spinner.Model
	loading bool
	buckets []model.Bucket
	width   int
	height  int
	confirm components.Confirm
}

// NewBucketsView creates a new buckets list view.
func NewBucketsView(client *api.Client) *BucketsView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	return &BucketsView{
		client:  client,
		spinner: s,
		loading: true,
	}
}

func (v *BucketsView) Title() string { return "Object Storage" }

func (v *BucketsView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchBuckets())
}

func (v *BucketsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if v.confirm.Active() {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			var cmd tea.Cmd
			v.confirm, cmd = v.confirm.Update(msg)
			return v, cmd
		case components.ConfirmResult:
			if msg.Confirmed {
				return v, v.deleteBucket(msg.Tag)
			}
			return v, nil
		}
		return v, nil
	}

	switch msg := msg.(type) {
	case components.ConfirmResult:
		if msg.Confirmed {
			return v, v.deleteBucket(msg.Tag)
		}
		return v, nil

	case bucketsLoadedMsg:
		v.loading = false
		v.buckets = msg.buckets
		v.rebuildTable()
		return v, nil

	case bucketDeletedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Bucket deleted"} },
			v.fetchBuckets(),
		)

	case shared.RefreshMsg:
		return v, v.fetchBuckets()

	case tea.KeyMsg:
		if v.loading {
			return v, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.buckets) {
				b := v.buckets[idx]
				return v, func() tea.Msg {
					return shared.NavigateToDetailMsg{
						Title: b.Name,
						Fields: []shared.DetailField{
							{Key: "ID", Value: b.ID},
							{Key: "Name", Value: b.Name},
							{Key: "Region", Value: b.Region},
							{Key: "Status", Value: b.Status},
						},
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("k"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.buckets) {
				return v, func() tea.Msg {
					return shared.NavigateToBucketKeysMsg{Bucket: v.buckets[idx]}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("x"))):
			if idx := v.table.Cursor(); idx >= 0 && idx < len(v.buckets) {
				b := v.buckets[idx]
				v.confirm = components.NewConfirm(
					fmt.Sprintf("Delete bucket %q?", b.Name),
					b.ID,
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

func (v *BucketsView) View() string {
	if v.confirm.Active() {
		return "\n" + v.confirm.View()
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading buckets...", v.spinner.View())
	}
	if len(v.buckets) == 0 {
		return "\n  No object storage buckets found."
	}
	return v.table.View()
}

func (v *BucketsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "enter", Desc: "detail"},
		{Key: "k", Desc: "keys"},
		{Key: "x", Desc: "delete"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *BucketsView) fetchBuckets() tea.Cmd {
	return func() tea.Msg {
		buckets, meta, err := v.client.ListBuckets(context.Background(), 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return bucketsLoadedMsg{buckets: buckets, meta: meta}
	}
}

func (v *BucketsView) deleteBucket(id string) tea.Cmd {
	return func() tea.Msg {
		err := v.client.DeleteBucket(context.Background(), id)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return bucketDeletedMsg{}
	}
}

func (v *BucketsView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Region", Width: 16},
		{Title: "Status", Width: 14},
	}

	rows := make([]table.Row, len(v.buckets))
	for i, b := range v.buckets {
		status := dash(b.Status)
		if b.Status != "" {
			status = plainStatusDot(b.Status) + " " + b.Status
		}
		rows[i] = table.Row{
			truncate(dash(b.Name), 30),
			truncate(dash(b.Region), 16),
			truncate(status, 14),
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

func (v *BucketsView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
