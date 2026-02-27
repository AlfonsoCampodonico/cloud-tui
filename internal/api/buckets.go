package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/alfonsocampodonico/cloud-tui/internal/model"
)

// ListBuckets returns all object storage buckets.
func (c *Client) ListBuckets(ctx context.Context, page int) ([]model.Bucket, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/object-storage-buckets", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing buckets: %w", err)
	}
	return DecodeList(resp, decodeBucket)
}

// GetBucket returns a single bucket by ID.
func (c *Client) GetBucket(ctx context.Context, id string) (model.Bucket, error) {
	resp, err := c.get(ctx, "/object-storage-buckets/"+id, nil)
	if err != nil {
		return model.Bucket{}, fmt.Errorf("getting bucket %s: %w", id, err)
	}
	return DecodeOne(resp, decodeBucket)
}

// DeleteBucket deletes an object storage bucket.
func (c *Client) DeleteBucket(ctx context.Context, id string) error {
	resp, err := c.delete(ctx, "/object-storage-buckets/"+id)
	if err != nil {
		return fmt.Errorf("deleting bucket %s: %w", id, err)
	}
	resp.Body.Close()
	return nil
}

// ListBucketKeys returns access keys for a bucket.
func (c *Client) ListBucketKeys(ctx context.Context, bucketID string, page int) ([]model.BucketKey, *Meta, error) {
	params := url.Values{}
	if page > 1 {
		params.Set("page", strconv.Itoa(page))
	}
	resp, err := c.get(ctx, "/object-storage-buckets/"+bucketID+"/keys", params)
	if err != nil {
		return nil, nil, fmt.Errorf("listing keys for bucket %s: %w", bucketID, err)
	}
	return DecodeList(resp, decodeBucketKey)
}

// CreateBucketKey creates a new access key for a bucket.
func (c *Client) CreateBucketKey(ctx context.Context, bucketID, name string) (model.BucketKey, error) {
	body := map[string]string{"name": name}
	resp, err := c.post(ctx, "/object-storage-buckets/"+bucketID+"/keys", body)
	if err != nil {
		return model.BucketKey{}, fmt.Errorf("creating key for bucket %s: %w", bucketID, err)
	}
	return DecodeOne(resp, decodeBucketKey)
}

func decodeBucket(obj ResourceObject) (model.Bucket, error) {
	var attrs struct {
		Name   string `json:"name"`
		Region string `json:"region"`
		Status string `json:"status"`
		TeamID string `json:"team_id"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.Bucket{}, err
	}
	return model.Bucket{
		ID:     obj.ID,
		Name:   attrs.Name,
		Region: attrs.Region,
		Status: attrs.Status,
		TeamID: attrs.TeamID,
	}, nil
}

func decodeBucketKey(obj ResourceObject) (model.BucketKey, error) {
	var attrs struct {
		Name      string `json:"name"`
		AccessKey string `json:"key"`
		SecretKey string `json:"secret"`
	}
	if err := json.Unmarshal(obj.Attributes, &attrs); err != nil {
		return model.BucketKey{}, err
	}
	return model.BucketKey{
		ID:        obj.ID,
		Name:      attrs.Name,
		AccessKey: attrs.AccessKey,
		SecretKey: attrs.SecretKey,
	}, nil
}
