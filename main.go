package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/views"
)

func main() {
	token := os.Getenv("LARAVEL_CLOUD_API_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "LARAVEL_CLOUD_API_TOKEN environment variable is required.")
		fmt.Fprintln(os.Stderr, "Generate one at: https://cloud.laravel.com → Settings → API Tokens")
		os.Exit(1)
	}

	var opts []api.Option
	if baseURL := os.Getenv("LARAVEL_CLOUD_BASE_URL"); baseURL != "" {
		opts = append(opts, api.WithBaseURL(baseURL))
	}

	client := api.NewClient(token, opts...)
	appsView := views.NewApplicationsView(client)
	app := ui.NewApp(client, appsView)

	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
