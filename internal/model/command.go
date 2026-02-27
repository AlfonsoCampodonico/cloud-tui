package model

// Command represents a Laravel Cloud command execution.
type Command struct {
	ID        string
	Command   string
	Status    string
	User      string
	CreatedAt string
}
