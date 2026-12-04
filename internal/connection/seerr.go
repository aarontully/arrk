package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

type SeerrClient struct{ api *serviceAPI }

func (c *SeerrClient) RequestJSON(ctx context.Context, method, path string, input, output any) error {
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

type SeerrStatus struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

func NewSeerrClient(baseURL, apiKey string) (*SeerrClient, error) {
	api, err := newServiceAPI(baseURL, "/api/v1", apiKey, "")
	if err != nil {
		return nil, err
	}
	return &SeerrClient{api: api}, nil
}

func (c *SeerrClient) Status(ctx context.Context) (SeerrStatus, error) {
	var status SeerrStatus
	err := c.api.request(ctx, "GET", "/status", nil, &status, "", "")
	if err != nil {
		return status, fmt.Errorf("Seerr status check failed: %w", err)
	}
	return status, nil
}
