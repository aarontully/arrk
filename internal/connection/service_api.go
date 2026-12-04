package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// serviceAPI supplies HTTP transport only. Each service client chooses its own
// paths, API version, authentication, and response types.
type serviceAPI struct {
	baseURL string
	prefix  string
	apiKey  string
	token   string
	client  *http.Client
}

func newServiceAPI(baseURL, prefix, apiKey, token string) (*serviceAPI, error) {
	baseURL = strings.TrimSpace(baseURL)
	if !strings.Contains(baseURL, "://") {
		baseURL = "http://" + baseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("service URL must be an absolute HTTP or HTTPS URL")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("service URL must not contain credentials, a query, or a fragment")
	}
	return &serviceAPI{
		baseURL: strings.TrimRight(parsed.String(), "/"),
		prefix:  strings.TrimRight(prefix, "/"),
		apiKey:  apiKey,
		token:   token,
		client:  &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *serviceAPI) request(ctx context.Context, method, path string, body io.Reader, result any, username, password string) error {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+c.prefix+path, body)
	if err != nil {
		return fmt.Errorf("could not create service request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		request.Header.Set("X-Api-Key", c.apiKey)
	}
	if c.token != "" {
		request.Header.Set("X-Plex-Token", c.token)
	}
	if username != "" || password != "" {
		request.SetBasicAuth(username, password)
	}
	response, err := c.client.Do(request)
	if err != nil {
		return fmt.Errorf("could not reach service: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("service returned HTTP %s", response.Status)
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 32<<20)).Decode(result); err != nil {
		return fmt.Errorf("could not read service response: %w", err)
	}
	return nil
}
