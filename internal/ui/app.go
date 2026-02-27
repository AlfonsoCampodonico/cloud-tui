package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/components"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
)

// View is the interface that all views must implement.
type View interface {
	tea.Model
	Title() string
	Hints() []components.KeyHint
}

// App is the root Bubble Tea model managing a view stack.
type App struct {
	client    *api.Client
	viewStack []View
	keys      KeyMap
	header    components.Header
	statusBar components.StatusBar
	toast     components.Toast
	width     int
	height    int
}

// NewApp creates a new root application model.
func NewApp(client *api.Client, initialView View) *App {
	return &App{
		client:    client,
		viewStack: []View{initialView},
		keys:      DefaultKeyMap(),
		header:    components.NewHeader(),
		statusBar: components.NewStatusBar(),
		toast:     components.NewToast(),
	}
}

func (a *App) Init() tea.Cmd {
	if len(a.viewStack) > 0 {
		return a.viewStack[0].Init()
	}
	return nil
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.header.SetWidth(msg.Width)
		a.statusBar.SetWidth(msg.Width)
		return a, a.resizeActiveView()

	case viewResizeMsg:
		// Internal resize after push/pop — don't overwrite a.width/a.height.
		return a, a.resizeActiveView()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, a.keys.Quit):
			return a, tea.Quit
		case key.Matches(msg, a.keys.Back):
			if len(a.viewStack) > 1 {
				a.viewStack = a.viewStack[:len(a.viewStack)-1]
				return a, func() tea.Msg { return viewResizeMsg{} }
			}
			return a, tea.Quit
		case key.Matches(msg, a.keys.Refresh):
			if v := a.activeView(); v != nil {
				updated, cmd := v.Update(shared.RefreshMsg{})
				a.viewStack[len(a.viewStack)-1] = updated.(View)
				return a, cmd
			}
			return a, nil
		}

	// Navigation messages
	case shared.NavigateToEnvironmentsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToDeploymentsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToLogsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToDomainsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToCommandsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToDetailMsg:
		return a, a.pushView(msg)
	case shared.NavigateToDatabasesMsg:
		return a, a.pushView(msg)
	case shared.NavigateToClusterDatabasesMsg:
		return a, a.pushView(msg)
	case shared.NavigateToCachesMsg:
		return a, a.pushView(msg)
	case shared.NavigateToBucketsMsg:
		return a, a.pushView(msg)
	case shared.NavigateToBucketKeysMsg:
		return a, a.pushView(msg)
	case shared.NavigateToVariablesMsg:
		return a, a.pushView(msg)
	case shared.NavigateBackMsg:
		if len(a.viewStack) > 1 {
			a.viewStack = a.viewStack[:len(a.viewStack)-1]
		}
		return a, nil

	// Toast messages
	case shared.ShowErrorMsg:
		cmd := a.toast.ShowError(msg.Err.Error())
		return a, cmd
	case shared.ShowSuccessMsg:
		cmd := a.toast.ShowSuccess(msg.Message)
		return a, tea.Batch(cmd, func() tea.Msg { return shared.RefreshMsg{} })
	case components.ToastDismissMsg:
		a.toast.Dismiss()
		return a, nil

	// Auto-refresh tick
	case tickMsg:
		if v := a.activeView(); v != nil {
			updated, cmd := v.Update(shared.RefreshMsg{})
			a.viewStack[len(a.viewStack)-1] = updated.(View)
			return a, tea.Batch(cmd, tickCmd())
		}
		return a, tickCmd()
	}

	// Forward all other messages to active view
	if v := a.activeView(); v != nil {
		updated, cmd := v.Update(msg)
		a.viewStack[len(a.viewStack)-1] = updated.(View)
		return a, cmd
	}

	return a, nil
}

func (a *App) View() string {
	if a.width == 0 {
		return "Initializing..."
	}

	crumbs := make([]string, len(a.viewStack))
	for i, v := range a.viewStack {
		crumbs[i] = v.Title()
	}

	header := a.header.View(crumbs)

	var body string
	if v := a.activeView(); v != nil {
		body = v.View()
	}

	toastView := a.toast.View()
	if toastView != "" {
		body = body + "\n" + toastView
	}

	var hints []components.KeyHint
	if v := a.activeView(); v != nil {
		hints = v.Hints()
	}
	statusBar := a.statusBar.View(hints)

	// Pad body to fill available height so status bar stays at bottom
	bodyH := a.bodyHeight()
	bodyLines := strings.Count(body, "\n") + 1
	if bodyLines < bodyH {
		body += strings.Repeat("\n", bodyH-bodyLines)
	}

	return header + "\n\n" + body + "\n" + statusBar
}

// bodyHeight returns the available height for the view body area,
// subtracting the header, status bar, and spacing.
func (a *App) bodyHeight() int {
	// Render header and status bar to measure their actual heights
	crumbs := make([]string, len(a.viewStack))
	for i, v := range a.viewStack {
		crumbs[i] = v.Title()
	}
	header := a.header.View(crumbs)
	headerLines := strings.Count(header, "\n") + 1

	var hints []components.KeyHint
	if v := a.activeView(); v != nil {
		hints = v.Hints()
	}
	statusBar := a.statusBar.View(hints)
	statusLines := strings.Count(statusBar, "\n") + 1

	// 2 for the "\n\n" gap between header and body, 1 for "\n" before status bar
	chrome := headerLines + statusLines + 3
	h := a.height - chrome
	if h < 5 {
		h = 5
	}
	return h
}

func (a *App) activeView() View {
	if len(a.viewStack) == 0 {
		return nil
	}
	return a.viewStack[len(a.viewStack)-1]
}

func (a *App) pushView(msg tea.Msg) tea.Cmd {
	var view View
	switch m := msg.(type) {
	case shared.NavigateToEnvironmentsMsg:
		view = newEnvironmentsView(a.client, m.App)
	case shared.NavigateToDeploymentsMsg:
		view = newDeploymentsView(a.client, m.Env)
	case shared.NavigateToLogsMsg:
		view = newLogsView(m.Title, m.Logs)
	case shared.NavigateToDomainsMsg:
		view = newDomainsView(a.client, m.Env)
	case shared.NavigateToCommandsMsg:
		view = newCommandsView(a.client, m.Env)
	case shared.NavigateToDetailMsg:
		view = newDetailView(m.Title, m.Fields)
	case shared.NavigateToDatabasesMsg:
		view = newDatabasesView(a.client)
	case shared.NavigateToClusterDatabasesMsg:
		view = newClusterDatabasesView(a.client, m.Cluster)
	case shared.NavigateToCachesMsg:
		view = newCachesView(a.client)
	case shared.NavigateToBucketsMsg:
		view = newBucketsView(a.client)
	case shared.NavigateToBucketKeysMsg:
		view = newBucketKeysView(a.client, m.Bucket)
	case shared.NavigateToVariablesMsg:
		view = newVariablesView(a.client, m.Env)
	default:
		return nil
	}

	a.viewStack = append(a.viewStack, view)
	return tea.Batch(
		view.Init(),
		func() tea.Msg { return viewResizeMsg{} },
	)
}

// viewResizeMsg is an internal message to resize the active view
// after push/pop without overwriting the stored terminal dimensions.
type viewResizeMsg struct{}

// resizeActiveView sends the correct body dimensions to the active view.
func (a *App) resizeActiveView() tea.Cmd {
	v := a.activeView()
	if v == nil {
		return nil
	}
	bodyMsg := tea.WindowSizeMsg{Width: a.width, Height: a.bodyHeight()}
	updated, cmd := v.Update(bodyMsg)
	a.viewStack[len(a.viewStack)-1] = updated.(View)
	return cmd
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
