package model

// Cache represents a Laravel Cloud cache (Valkey/Redis).
type Cache struct {
	ID      string
	Name    string
	Type    string // valkey, redis
	Version string
	Region  string
	Status  string
	Size    string // e.g. "256mb"
	TeamID  string
}
