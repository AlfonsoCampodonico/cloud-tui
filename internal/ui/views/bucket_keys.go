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

type bucketKeysLoadedMsg struct {
	keys []model.BucketKey
	meta *api.Meta
}

type bucketKeyCreatedMsg struct {
	key model.BucketKey
}

// BucketKeysView displays a table of access keys for a bucket.
type BucketKeysView struct {
	client  *api.Client
	bucket  model.Bucket
	table   table.Model
	spinner spinner.Model
	loading bool
	keys    []model.BucketKey
	width   int
	height  int
	input   textinput.Model
	inputOn bool
}

// NewBucketKeysView creates a new bucket keys list view.
func NewBucketKeysView(client *api.Client, bucket model.Bucket) *BucketKeysView {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF2D20"))

	ti := textinput.New()
	ti.Placeholder = "key-name"
	ti.CharLimit = 100
	ti.Width = 40

	return &BucketKeysView{
		client:  client,
		bucket:  bucket,
		spinner: s,
		loading: true,
		input:   ti,
	}
}

func (v *BucketKeysView) Title() string { return v.bucket.Name + " Keys" }

func (v *BucketKeysView) Init() tea.Cmd {
	return tea.Batch(v.spinner.Tick, v.fetchKeys())
}

func (v *BucketKeysView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if v.inputOn {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				name := v.input.Value()
				if name != "" {
					v.inputOn = false
					v.input.Reset()
					return v, v.createKey(name)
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
	case bucketKeysLoadedMsg:
		v.loading = false
		v.keys = msg.keys
		v.rebuildTable()
		return v, nil

	case bucketKeyCreatedMsg:
		return v, tea.Batch(
			func() tea.Msg { return shared.ShowSuccessMsg{Message: "Key created"} },
			v.fetchKeys(),
		)

	case shared.RefreshMsg:
		return v, v.fetchKeys()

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

func (v *BucketKeysView) View() string {
	if v.inputOn {
		prompt := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2D20")).
			Bold(true).
			Render("Key name: ")
		return fmt.Sprintf("\n  %s%s\n\n  Press enter to create, esc to cancel", prompt, v.input.View())
	}
	if v.loading {
		return fmt.Sprintf("\n  %s Loading keys...", v.spinner.View())
	}
	if len(v.keys) == 0 {
		return "\n  No keys found. Press 'n' to create a new key."
	}
	return v.table.View()
}

func (v *BucketKeysView) Hints() []components.KeyHint {
	if v.inputOn {
		return []components.KeyHint{
			{Key: "enter", Desc: "create"},
			{Key: "esc", Desc: "cancel"},
		}
	}
	return []components.KeyHint{
		{Key: "n", Desc: "new key"},
		{Key: "R", Desc: "refresh"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *BucketKeysView) fetchKeys() tea.Cmd {
	return func() tea.Msg {
		keys, meta, err := v.client.ListBucketKeys(context.Background(), v.bucket.ID, 1)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return bucketKeysLoadedMsg{keys: keys, meta: meta}
	}
}

func (v *BucketKeysView) createKey(name string) tea.Cmd {
	return func() tea.Msg {
		k, err := v.client.CreateBucketKey(context.Background(), v.bucket.ID, name)
		if err != nil {
			return shared.ShowErrorMsg{Err: err}
		}
		return bucketKeyCreatedMsg{key: k}
	}
}

func (v *BucketKeysView) rebuildTable() {
	columns := []table.Column{
		{Title: "Name", Width: 24},
		{Title: "Access Key", Width: 30},
		{Title: "Secret Key", Width: 30},
	}

	rows := make([]table.Row, len(v.keys))
	for i, k := range v.keys {
		secret := dash(k.SecretKey)
		if len(k.SecretKey) > 8 {
			secret = k.SecretKey[:8] + "..."
		}
		rows[i] = table.Row{
			truncate(dash(k.Name), 24),
			truncate(dash(k.AccessKey), 30),
			truncate(secret, 30),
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

func (v *BucketKeysView) tableHeight() int {
	h := v.height - 2
	if h < 5 {
		h = 5
	}
	return h
}
