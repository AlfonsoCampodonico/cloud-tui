package model

// DatabaseCluster represents a Laravel Cloud database cluster.
type DatabaseCluster struct {
	ID      string
	Name    string
	Type    string // mysql, postgres, mariadb
	Version string
	Region  string
	Status  string // pending, available, failed, deleting
	Storage int    // GB
	TeamID  string
}

// Database represents an individual database (schema) within a cluster.
type Database struct {
	ID        string
	Name      string
	Status    string
	ClusterID string
}
