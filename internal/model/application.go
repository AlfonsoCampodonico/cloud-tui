package model

// Application represents a Laravel Cloud application.
type Application struct {
	ID        string
	Name      string
	Slug      string
	Region    string
	AvatarURL string
	CreatedAt string
}
