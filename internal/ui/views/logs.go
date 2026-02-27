package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
)

// LogsView displays scrollable log output.
type LogsView struct {
	title    string
	logs     []string
	viewport viewport.Model
	ready    bool
	width    int
	height   int
}

// NewLogsView creates a new log viewer.
func NewLogsView(title string, logs []string) *LogsView {
	return &LogsView{
		title: title,
		logs:  logs,
	}
}

func (v *LogsView) Title() string { return v.title }

func (v *LogsView) Init() tea.Cmd { return nil }

func (v *LogsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height
		h := msg.Height - 6
		if h < 3 {
			h = 3
		}
		if !v.ready {
			v.viewport = viewport.New(msg.Width, h)
			v.viewport.Style = lipgloss.NewStyle().PaddingLeft(1)
			v.viewport.SetContent(v.content())
			v.viewport.GotoBottom()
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

func (v *LogsView) View() string {
	if !v.ready {
		return "\n  Loading logs..."
	}
	if len(v.logs) == 0 {
		return "\n  No logs available."
	}
	return v.viewport.View()
}

// Hints returns keybinding hints for the status bar.
func (v *LogsView) Hints() []components.KeyHint {
	return []components.KeyHint{
		{Key: "j/k", Desc: "scroll"},
		{Key: "g", Desc: "top"},
		{Key: "G", Desc: "bottom"},
		{Key: "esc", Desc: "back"},
	}
}

func (v *LogsView) content() string {
	if len(v.logs) == 0 {
		return "No logs available."
	}
	return strings.Join(v.logs, "\n")
}
