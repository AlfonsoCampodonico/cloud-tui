package model

// Bucket represents a Laravel Cloud object storage bucket.
type Bucket struct {
	ID     string
	Name   string
	Region string
	Status string
	TeamID string
}

// BucketKey represents an access key for an object storage bucket.
type BucketKey struct {
	ID        string
	Name      string
	AccessKey string
	SecretKey string
}
