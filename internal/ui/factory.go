package ui

import (
	"github.com/alfonsocampodonico/cloud-tui/internal/api"
	"github.com/alfonsocampodonico/cloud-tui/internal/model"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/shared"
	"github.com/alfonsocampodonico/cloud-tui/internal/ui/views"
)

// View factory functions — these avoid circular imports between ui and views packages.

func newEnvironmentsView(client *api.Client, app model.Application) View {
	return views.NewEnvironmentsView(client, app)
}

func newDeploymentsView(client *api.Client, env model.Environment) View {
	return views.NewDeploymentsView(client, env)
}

func newLogsView(title string, logs []string) View {
	return views.NewLogsView(title, logs)
}

func newDomainsView(client *api.Client, env model.Environment) View {
	return views.NewDomainsView(client, env)
}

func newCommandsView(client *api.Client, env model.Environment) View {
	return views.NewCommandsView(client, env)
}

func newDetailView(title string, fields []shared.DetailField) View {
	return views.NewDetailView(title, fields)
}

func newDatabasesView(client *api.Client) View {
	return views.NewDatabasesView(client)
}

func newClusterDatabasesView(client *api.Client, cluster model.DatabaseCluster) View {
	return views.NewClusterDatabasesView(client, cluster)
}

func newCachesView(client *api.Client) View {
	return views.NewCachesView(client)
}

func newBucketsView(client *api.Client) View {
	return views.NewBucketsView(client)
}

func newBucketKeysView(client *api.Client, bucket model.Bucket) View {
	return views.NewBucketKeysView(client, bucket)
}

func newVariablesView(client *api.Client, env model.Environment) View {
	return views.NewVariablesView(client, env)
}
