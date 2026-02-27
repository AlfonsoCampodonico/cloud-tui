package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListApplications returns all applications for the authenticated user.
func (c *Client) ListApplications(ctx context.Context, page int) ([]model.Application, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/applications", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing applications: %w", err)
	}
	return DecodeList(resp, decodeApplication)
}

// GetApplication returns a single application by ID.
func (c *Client) GetApplication(ctx context.Context, id string) (model.Application, error) {
	resp, err := c.get(ctx, "/applications/"+id, nil)
	if err != nil {
		return model.Application{}, fmt.Errorf("getting application %s: %w", id, err)
	}
	return DecodeOne(resp, decodeApplication)
}

func decodeApplication(obj ResourceObject) (model.Application, error) {
	var attrs struct {
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Region    string `json:"region"`
		AvatarURL string `json:"avatar_url"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Application{}, err
	}
	return model.Application{
		ID:        obj.ID,
		Name:      attrs.Name,
		Slug:      attrs.Slug,
		Region:    attrs.Region,
		AvatarURL: attrs.AvatarURL,
		CreatedAt: attrs.CreatedAt,
	}, nil
}
