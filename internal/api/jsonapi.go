package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ResourceObject represents a single JSON:API resource object.
type ResourceObject struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Attributes    json.RawMessage `json:"attributes"`
	Relationships json.RawMessage `json:"relationships,omitempty"`
}

// Links holds JSON:API pagination links.
type Links struct {
	First string  `json:"first"`
	Last  string  `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

// Meta holds JSON:API response metadata.
type Meta struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	From        int `json:"from"`
	To          int `json:"to"`
}

// listResponse is the JSON:API envelope for collections.
type listResponse struct {
	Data  []ResourceObject `json:"data"`
	Links *Links           `json:"links,omitempty"`
	Meta  *Meta            `json:"meta,omitempty"`
}

// singleResponse is the JSON:API envelope for a single resource.
type singleResponse struct {
	Data ResourceObject `json:"data"`
}

// DecodeList reads a JSON:API collection response, decoding each resource
// using the provided decode function. Returns the decoded items and pagination metadata.
func DecodeList[T any](resp *http.Response, decode func(ResourceObject) (T, error)) ([]T, *Meta, error) {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("reading response body: %w", err)
	}

	var envelope listResponse
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, nil, fmt.Errorf("decoding JSON:API response: %w", err)
	}

	items := make([]T, 0, len(envelope.Data))
	for _, obj := range envelope.Data {
		item, err := decode(obj)
		if err != nil {
			return nil, nil, fmt.Errorf("decoding resource %s/%s: %w", obj.Type, obj.ID, err)
		}
		items = append(items, item)
	}

	return items, envelope.Meta, nil
}

// DecodeOne reads a JSON:API single resource response.
func DecodeOne[T any](resp *http.Response, decode func(ResourceObject) (T, error)) (T, error) {
	defer resp.Body.Close()

	var zero T
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, fmt.Errorf("reading response body: %w", err)
	}

	var envelope singleResponse
	if err := json.Unmarshal(body, &envelope); err != nil {
		return zero, fmt.Errorf("decoding JSON:API response: %w", err)
	}

	return decode(envelope.Data)
}
