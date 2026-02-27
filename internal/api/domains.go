package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListDomains returns domains for an environment.
func (c *Client) ListDomains(ctx context.Context, envID string, page int) ([]model.Domain, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/environments/"+envID+"/domains", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing domains for env %s: %w", envID, err)
	}
	return DecodeList(resp, decodeDomain)
}

// GetDomain returns a single domain by ID.
func (c *Client) GetDomain(ctx context.Context, id string) (model.Domain, error) {
	resp, err := c.get(ctx, "/domains/"+id, nil)
	if err != nil {
		return model.Domain{}, fmt.Errorf("getting domain %s: %w", id, err)
	}
	return DecodeOne(resp, decodeDomain)
}

func decodeDomain(obj ResourceObject) (model.Domain, error) {
	var attrs struct {
		Domain            string `json:"domain"`
		Status            string `json:"status"`
		CertificateStatus string `json:"certificate_status"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Domain{}, err
	}
	return model.Domain{
		ID:                obj.ID,
		Domain:            attrs.Domain,
		Status:            attrs.Status,
		CertificateStatus: attrs.CertificateStatus,
	}, nil
}
