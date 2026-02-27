package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListDeployments returns deployments for an environment.
func (c *Client) ListDeployments(ctx context.Context, envID string, page int) ([]model.Deployment, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/environments/"+envID+"/deployments", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing deployments for env %s: %w", envID, err)
	}
	deploys, meta, err := DecodeList(resp, decodeDeployment)
	if err != nil {
		return nil, nil, err
	}
	for i := range deploys {
		deploys[i].EnvironmentID = envID
	}
	return deploys, meta, nil
}

// GetDeployment returns a single deployment by ID.
func (c *Client) GetDeployment(ctx context.Context, id string) (model.Deployment, error) {
	resp, err := c.get(ctx, "/deployments/"+id, nil)
	if err != nil {
		return model.Deployment{}, fmt.Errorf("getting deployment %s: %w", id, err)
	}
	return DecodeOne(resp, decodeDeployment)
}

// CreateDeployment triggers a new deployment for an environment.
func (c *Client) CreateDeployment(ctx context.Context, envID string) (model.Deployment, error) {
	resp, err := c.post(ctx, "/environments/"+envID+"/deployments", nil)
	if err != nil {
		return model.Deployment{}, fmt.Errorf("creating deployment for env %s: %w", envID, err)
	}
	return DecodeOne(resp, decodeDeployment)
}

// GetDeploymentLogs returns logs for a deployment.
func (c *Client) GetDeploymentLogs(ctx context.Context, id string) ([]string, error) {
	resp, err := c.get(ctx, "/deployments/"+id+"/logs", nil)
	if err != nil {
		return nil, fmt.Errorf("getting logs for deployment %s: %w", id, err)
	}
	defer resp.Body.Close()
	return decodeLogs(resp)
}

func decodeDeployment(obj ResourceObject) (model.Deployment, error) {
	var attrs struct {
		Status        string `json:"status"`
		BranchName    string `json:"branch_name"`
		CommitHash    string `json:"commit_hash"`
		CommitMessage string `json:"commit_message"`
		CommitAuthor  string `json:"commit_author"`
		FailureReason string `json:"failure_reason"`
		StartedAt     string `json:"started_at"`
		FinishedAt    string `json:"finished_at"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Deployment{}, err
	}
	return model.Deployment{
		ID:            obj.ID,
		Status:        model.DeploymentStatus(attrs.Status),
		BranchName:    attrs.BranchName,
		CommitHash:    attrs.CommitHash,
		CommitMessage: attrs.CommitMessage,
		CommitAuthor:  attrs.CommitAuthor,
		FailureReason: attrs.FailureReason,
		StartedAt:     attrs.StartedAt,
		FinishedAt:    attrs.FinishedAt,
	}, nil
}
