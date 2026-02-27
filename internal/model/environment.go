package model

// EnvironmentStatus represents the status of an environment.
type EnvironmentStatus string

const (
	EnvStatusDeploying   EnvironmentStatus = "deploying"
	EnvStatusRunning     EnvironmentStatus = "running"
	EnvStatusHibernating EnvironmentStatus = "hibernating"
	EnvStatusStopped     EnvironmentStatus = "stopped"
)

// Environment represents a Laravel Cloud environment.
type Environment struct {
	ID            string
	Name          string
	Slug          string
	Status        EnvironmentStatus
	PHPVersion    string
	NodeVersion   string
	BuildCommand  string
	DeployCommand string
	UsesOctane    bool
	VanityDomain  string
	ApplicationID string
}
