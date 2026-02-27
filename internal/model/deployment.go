package model

// DeploymentStatus represents the status of a deployment.
type DeploymentStatus string

const (
	DeployPending   DeploymentStatus = "pending"
	DeployBuilding  DeploymentStatus = "building"
	DeployDeploying DeploymentStatus = "deploying"
	DeploySucceeded DeploymentStatus = "succeeded"
	DeployFailed    DeploymentStatus = "failed"
	DeployCancelled DeploymentStatus = "cancelled"
)

// Deployment represents a Laravel Cloud deployment.
type Deployment struct {
	ID            string
	Status        DeploymentStatus
	BranchName    string
	CommitHash    string
	CommitMessage string
	CommitAuthor  string
	FailureReason string
	StartedAt     string
	FinishedAt    string
	EnvironmentID string
}
