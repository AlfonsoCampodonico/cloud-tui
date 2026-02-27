package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListEnvironmentVariables returns environment variables for an environment.
func (c *Client) ListEnvironmentVariables(ctx context.Context, envID string, page int) ([]model.EnvironmentVariable, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/environments/"+envID+"/environment-variables", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing env vars for env %s: %w", envID, err)
	}
	return DecodeList(resp, decodeEnvironmentVariable)
}

// CreateEnvironmentVariable creates a new environment variable.
func (c *Client) CreateEnvironmentVariable(ctx context.Context, envID, key, value string) (model.EnvironmentVariable, error) {
	body := map[string]string{
		"key":   key,
		"value": value,
	}
	resp, err := c.post(ctx, "/environments/"+envID+"/environment-variables", body)
	if err != nil {
		return model.EnvironmentVariable{}, fmt.Errorf("creating env var for env %s: %w", envID, err)
	}
	return DecodeOne(resp, decodeEnvironmentVariable)
}

// UpdateEnvironmentVariable updates an existing environment variable.
func (c *Client) UpdateEnvironmentVariable(ctx context.Context, id, value string) (model.EnvironmentVariable, error) {
	body := map[string]string{
		"value": value,
	}
	resp, err := c.patch(ctx, "/environment-variables/"+id, body)
	if err != nil {
		return model.EnvironmentVariable{}, fmt.Errorf("updating env var %s: %w", id, err)
	}
	return DecodeOne(resp, decodeEnvironmentVariable)
}

// DeleteEnvironmentVariable deletes an environment variable.
func (c *Client) DeleteEnvironmentVariable(ctx context.Context, id string) error {
	resp, err := c.delete(ctx, "/environment-variables/"+id)
	if err != nil {
		return fmt.Errorf("deleting env var %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

func decodeEnvironmentVariable(obj ResourceObject) (model.EnvironmentVariable, error) {
	var attrs struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.EnvironmentVariable{}, err
	}
	return model.EnvironmentVariable{
		ID:    obj.ID,
		Key:   attrs.Key,
		Value: attrs.Value,
	}, nil
}
