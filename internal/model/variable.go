package model

// EnvironmentVariable represents an environment variable in Laravel Cloud.
type EnvironmentVariable struct {
	ID    string
	Key   string
	Value string
}
