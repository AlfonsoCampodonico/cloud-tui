package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListCaches returns all caches.
func (c *Client) ListCaches(ctx context.Context, page int) ([]model.Cache, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/caches", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing caches: %w", err)
	}
	return DecodeList(resp, decodeCache)
}

// GetCache returns a single cache by ID.
func (c *Client) GetCache(ctx context.Context, id string) (model.Cache, error) {
	resp, err := c.get(ctx, "/caches/"+id, nil)
	if err != nil {
		return model.Cache{}, fmt.Errorf("getting cache %s: %w", id, err)
	}
	return DecodeOne(resp, decodeCache)
}

// DeleteCache deletes a cache.
func (c *Client) DeleteCache(ctx context.Context, id string) error {
	resp, err := c.delete(ctx, "/caches/"+id)
	if err != nil {
		return fmt.Errorf("deleting cache %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

func decodeCache(obj ResourceObject) (model.Cache, error) {
	var attrs struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		Version string `json:"version"`
		Region  string `json:"region"`
		Status  string `json:"status"`
		Size    string `json:"size"`
		TeamID  string `json:"team_id"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Cache{}, err
	}
	return model.Cache{
		ID:      obj.ID,
		Name:    attrs.Name,
		Type:    attrs.Type,
		Version: attrs.Version,
		Region:  attrs.Region,
		Status:  attrs.Status,
		Size:    attrs.Size,
		TeamID:  attrs.TeamID,
	}, nil
}
