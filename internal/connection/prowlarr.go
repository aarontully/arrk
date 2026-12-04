package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

type ProwlarrClient struct{ api *serviceAPI }

func (c *ProwlarrClient) RequestJSON(ctx context.Context, method, path string, input, output any) error {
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

func NewProwlarrClient(baseURL, apiKey string) (*ProwlarrClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("Prowlarr API key is required")
	}
	api, err := newServiceAPI(baseURL, "/api/v1", apiKey, "")
	if err != nil {
		return nil, err
	}
	return &ProwlarrClient{api: api}, nil
}

func (c *ProwlarrClient) SystemStatus(ctx context.Context) (SystemStatus, error) {
	var status SystemStatus
	err := c.api.request(ctx, "GET", "/system/status", nil, &status, "", "")
	return status, err
}

func (c *ProwlarrClient) Health(ctx context.Context) ([]HealthIssue, error) {
	var issues []HealthIssue
	err := c.api.request(ctx, "GET", "/health", nil, &issues, "", "")
	return issues, err
}
