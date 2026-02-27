package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListEnvironments returns all environments for an application.
func (c *Client) ListEnvironments(ctx context.Context, appID string, page int) ([]model.Environment, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/applications/"+appID+"/environments", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing environments for app %s: %w", appID, err)
	}
	envs, meta, err := DecodeList(resp, decodeEnvironment)
	if err != nil {
		return nil, nil, err
	}
	for i := range envs {
		envs[i].ApplicationID = appID
	}
	return envs, meta, nil
}

// GetEnvironment returns a single environment by ID.
func (c *Client) GetEnvironment(ctx context.Context, id string) (model.Environment, error) {
	resp, err := c.get(ctx, "/environments/"+id, nil)
	if err != nil {
		return model.Environment{}, fmt.Errorf("getting environment %s: %w", id, err)
	}
	return DecodeOne(resp, decodeEnvironment)
}

// StartEnvironment starts a stopped environment.
func (c *Client) StartEnvironment(ctx context.Context, id string) error {
	resp, err := c.post(ctx, "/environments/"+id+"/start", nil)
	if err != nil {
		return fmt.Errorf("starting environment %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

// StopEnvironment stops a running environment.
func (c *Client) StopEnvironment(ctx context.Context, id string) error {
	resp, err := c.post(ctx, "/environments/"+id+"/stop", nil)
	if err != nil {
		return fmt.Errorf("stopping environment %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

// GetEnvironmentLogs returns logs for an environment.
func (c *Client) GetEnvironmentLogs(ctx context.Context, id string) ([]string, error) {
	resp, err := c.get(ctx, "/environments/"+id+"/logs", nil)
	if err != nil {
		return nil, fmt.Errorf("getting logs for environment %s: %w", id, err)
	}
	defer resp.Body.Close()
	return decodeLogs(resp)
}

func decodeEnvironment(obj ResourceObject) (model.Environment, error) {
	var attrs struct {
		Name          string `json:"name"`
		Slug          string `json:"slug"`
		Status        string `json:"status"`
		PHPVersion    string `json:"php_major_version"`
		NodeVersion   string `json:"node_version"`
		BuildCommand  string `json:"build_command"`
		DeployCommand string `json:"deploy_command"`
		UsesOctane    bool   `json:"uses_octane"`
		VanityDomain  string `json:"vanity_domain"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Environment{}, err
	}
	return model.Environment{
		ID:            obj.ID,
		Name:          attrs.Name,
		Slug:          attrs.Slug,
		Status:        model.EnvironmentStatus(attrs.Status),
		PHPVersion:    attrs.PHPVersion,
		NodeVersion:   attrs.NodeVersion,
		BuildCommand:  attrs.BuildCommand,
		DeployCommand: attrs.DeployCommand,
		UsesOctane:    attrs.UsesOctane,
		VanityDomain:  attrs.VanityDomain,
	}, nil
}
