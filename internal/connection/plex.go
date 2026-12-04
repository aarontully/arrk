package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type PlexClient struct{ api *serviceAPI }

func (c *PlexClient) RequestJSON(ctx context.Context, method, path string, input, output any) error {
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

type PlexInfo struct {
	MediaContainer struct {
		Version           string `json:"version"`
		FriendlyName      string `json:"friendlyName"`
		MachineIdentifier string `json:"machineIdentifier"`
	} `json:"MediaContainer"`
}

func NewPlexClient(baseURL, token string) (*PlexClient, error) {
	if token == "" {
		return nil, fmt.Errorf("Plex token is required")
	}
	api, err := newServiceAPI(baseURL, "", "", token)
	if err != nil {
		return nil, err
	}
	return &PlexClient{api: api}, nil
}

func (c *PlexClient) Info(ctx context.Context) (PlexInfo, error) {
	var info PlexInfo
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api.baseURL+"/", nil)
	if err != nil {
		return info, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Plex-Token", c.api.token)
	request.Header.Set("X-Plex-Client-Identifier", "arrk-cli")
	response, err := c.api.client.Do(request)
	if err != nil {
		return info, fmt.Errorf("could not reach Plex: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return info, fmt.Errorf("Plex returned HTTP %s", response.Status)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&info); err != nil {
		return info, fmt.Errorf("could not read Plex server info: %w", err)
	}
	if strings.TrimSpace(info.MediaContainer.Version) == "" {
		return info, fmt.Errorf("Plex returned no server version")
	}
	return info, nil
}
