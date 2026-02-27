package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListDatabaseClusters returns all database clusters.
func (c *Client) ListDatabaseClusters(ctx context.Context, page int) ([]model.DatabaseCluster, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/databases/clusters", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing database clusters: %w", err)
	}
	return DecodeList(resp, decodeDatabaseCluster)
}

// GetDatabaseCluster returns a single database cluster by ID.
func (c *Client) GetDatabaseCluster(ctx context.Context, id string) (model.DatabaseCluster, error) {
	resp, err := c.get(ctx, "/databases/clusters/"+id, nil)
	if err != nil {
		return model.DatabaseCluster{}, fmt.Errorf("getting database cluster %s: %w", id, err)
	}
	return DecodeOne(resp, decodeDatabaseCluster)
}

// DeleteDatabaseCluster deletes a database cluster.
func (c *Client) DeleteDatabaseCluster(ctx context.Context, id string) error {
	resp, err := c.delete(ctx, "/databases/clusters/"+id)
	if err != nil {
		return fmt.Errorf("deleting database cluster %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

// CreateDatabaseSnapshot creates a snapshot of a database cluster.
func (c *Client) CreateDatabaseSnapshot(ctx context.Context, clusterID string) error {
	resp, err := c.post(ctx, "/databases/clusters/"+clusterID+"/snapshots", nil)
	if err != nil {
		return fmt.Errorf("creating snapshot for cluster %s: %w", clusterID, err)
	}
	resp.Body.Close()
	return nil
}

// ListClusterDatabases returns databases within a specific cluster.
func (c *Client) ListClusterDatabases(ctx context.Context, clusterID string, page int) ([]model.Database, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/databases/clusters/"+clusterID+"/databases", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing databases for cluster %s: %w", clusterID, err)
	}
	return DecodeList(resp, decodeDatabase)
}

// DeleteClusterDatabase deletes a database within a cluster.
func (c *Client) DeleteClusterDatabase(ctx context.Context, clusterID, dbID string) error {
	resp, err := c.delete(ctx, "/databases/clusters/"+clusterID+"/databases/"+dbID)
	if err != nil {
		return fmt.Errorf("deleting database %s in cluster %s: %w", dbID, clusterID, err)
	}
	resp.Body.Close()
	return nil
}

func decodeDatabase(obj ResourceObject) (model.Database, error) {
	var attrs struct {
		Name      string `json:"name"`
		Status    string `json:"status"`
		ClusterID string `json:"cluster_id"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Database{}, err
	}
	return model.Database{
		ID:        obj.ID,
		Name:      attrs.Name,
		Status:    attrs.Status,
		ClusterID: attrs.ClusterID,
	}, nil
}

func decodeDatabaseCluster(obj ResourceObject) (model.DatabaseCluster, error) {
	var attrs struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		Version string `json:"version"`
		Region  string `json:"region"`
		Status  string `json:"status"`
		Storage int    `json:"storage"`
		TeamID  string `json:"team_id"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.DatabaseCluster{}, err
	}
	return model.DatabaseCluster{
		ID:      obj.ID,
		Name:    attrs.Name,
		Type:    attrs.Type,
		Version: attrs.Version,
		Region:  attrs.Region,
		Status:  attrs.Status,
		Storage: attrs.Storage,
		TeamID:  attrs.TeamID,
	}, nil
}
