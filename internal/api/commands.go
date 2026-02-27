package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListCommands returns commands for an environment.
func (c *Client) ListCommands(ctx context.Context, envID string, page int) ([]model.Command, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/environments/"+envID+"/commands", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing commands for env %s: %w", envID, err)
	}
	return DecodeList(resp, decodeCommand)
}

// CreateCommand runs a command in an environment.
func (c *Client) CreateCommand(ctx context.Context, envID string, command string) (model.Command, error) {
	body := map[string]string{"command": command}
	resp, err := c.post(ctx, "/environments/"+envID+"/commands", body)
	if err != nil {
		return model.Command{}, fmt.Errorf("creating command for env %s: %w", envID, err)
	}
	return DecodeOne(resp, decodeCommand)
}

func decodeCommand(obj ResourceObject) (model.Command, error) {
	var attrs struct {
		Command   string `json:"command"`
		Status    string `json:"status"`
		User      string `json:"user"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Command{}, err
	}
	return model.Command{
		ID:        obj.ID,
		Command:   attrs.Command,
		Status:    attrs.Status,
		User:      attrs.User,
		CreatedAt: attrs.CreatedAt,
	}, nil
}
