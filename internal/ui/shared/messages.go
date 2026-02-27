package shared

import (
	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// Navigation messages — sent by views, handled by root App model.

// NavigateToEnvironmentsMsg triggers navigation to an application's environments.
type NavigateToEnvironmentsMsg struct {
	App model.Application
}

// NavigateToDeploymentsMsg triggers navigation to an environment's deployments.
type NavigateToDeploymentsMsg struct {
	Env model.Environment
}

// NavigateToLogsMsg triggers navigation to environment or deployment logs.
type NavigateToLogsMsg struct {
	Title string
	Logs  []string
}

// NavigateToDomainsMsg triggers navigation to an environment's domains.
type NavigateToDomainsMsg struct {
	Env model.Environment
}

// NavigateToCommandsMsg triggers navigation to an environment's commands.
type NavigateToCommandsMsg struct {
	Env model.Environment
}

// NavigateToDetailMsg triggers a detail/inspect view.
type NavigateToDetailMsg struct {
	Title  string
	Fields []DetailField
}

// DetailField is a key-value pair for the detail view.
type DetailField struct {
	Key   string
	Value string
}

// NavigateToDatabasesMsg triggers navigation to database clusters.
type NavigateToDatabasesMsg struct{}

// NavigateToClusterDatabasesMsg triggers navigation to databases within a cluster.
type NavigateToClusterDatabasesMsg struct {
	Cluster model.DatabaseCluster
}

// NavigateToCachesMsg triggers navigation to caches.
type NavigateToCachesMsg struct{}

// NavigateToBucketsMsg triggers navigation to object storage buckets.
type NavigateToBucketsMsg struct{}

// NavigateToBucketKeysMsg triggers navigation to a bucket's keys.
type NavigateToBucketKeysMsg struct {
	Bucket model.Bucket
}

// NavigateToVariablesMsg triggers navigation to an environment's variables.
type NavigateToVariablesMsg struct {
	Env model.Environment
}

// NavigateBackMsg pops the current view off the stack.
type NavigateBackMsg struct{}

// ShowErrorMsg displays an error toast.
type ShowErrorMsg struct {
	Err error
}

// ShowSuccessMsg displays a success toast.
type ShowSuccessMsg struct {
	Message string
}

// RefreshMsg triggers a data refresh on the current view.
type RefreshMsg struct{}
