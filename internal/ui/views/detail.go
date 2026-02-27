package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
)

var (
	detailKeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2D20")).
			Bold(true).
			Width(18).
			Align(lipgloss.Right).
			PaddingRight(2)

	detailValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#f5f5f6"))
)

// DetailView displays a key-value detail/inspect view.
type DetailView struct {
	title    string
	fields   []shared.DetailField
	viewport viewport.Model
	ready    bool
	width    int
	height   int
}

// NewDetailView creates a new detail view.
func NewDetailView(title string, fields []shared.DetailField) *DetailView {
	return &DetailView{
		title:  title,
		fields: fields,
	}
}

func (v *DetailView) Title() string { return v.title }

func (v *DetailView) Init() tea.Cmd { return nil }

func (v *DetailView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height
		h := msg.Height - 1
		if h < 5 {
			h = 5
		}
		if !v.ready {
			v.viewport = viewport.New(msg.Width, h)
			v.viewport.Style = lipgloss.NewStyle().PaddingLeft(1)
			v.viewport.SetContent(v.content())
			v.ready = true
		} else {
			v.viewport.Width = msg.Width
			v.viewport.Height = h
		}
		return v, nil
	}

	if v.ready {
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(msg)
		return v, cmd
	}
	return v, nil
}

func (v *DetailView) View() string {
	if !v.ready {
		return "\n  Loading..."
	}
	return v.viewport.View()
}

// Hints returns keybinding hints for the status bar.
func (v *DetailView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "j/k", Desc: "scroll"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *DetailView) content() string {
	var b strings.Builder
	b.WriteString("\n")
	for _, f := range v.fields {
		val := f.Value
		if val == "" {
			val = "-"
		}
		line := fmt.Sprintf("%s%s\n",
			detailKeyStyle.Render(f.Key+":"),
			detailValueStyle.Render(val),
		)
		b.WriteString(line)
	}
	return b.String()
}
