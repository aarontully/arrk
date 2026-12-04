package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

type RadarrClient struct{ api *serviceAPI }

func NewRadarrClient(baseURL, apiKey string) (*RadarrClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("Radarr API key is required")
	}
	api, err := newServiceAPI(baseURL, "/api/v3", apiKey, "")
	if err != nil {
		return nil, err
	}
	return &RadarrClient{api: api}, nil
}

func (c *RadarrClient) SystemStatus(ctx context.Context) (SystemStatus, error) {
	var status SystemStatus
	err := c.api.request(ctx, "GET", "/system/status", nil, &status, "", "")
	return status, err
}

func (c *RadarrClient) Health(ctx context.Context) ([]HealthIssue, error) {
	var issues []HealthIssue
	err := c.api.request(ctx, "GET", "/health", nil, &issues, "", "")
	return issues, err
}

// RequestJSON sends an app-specific request under Radarr's API prefix.
func (c *RadarrClient) RequestJSON(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	return c.api.request(ctx, method, path, body, output, "", "")
}
