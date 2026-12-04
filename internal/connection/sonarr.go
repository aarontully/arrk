package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type SonarrClient struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type SystemStatus struct {
	AppName      string `json:"appName"`
	InstanceName string `json:"instanceName"`
	Version      string `json:"version"`
	OSName       string `json:"osName"`
	IsDocker     bool   `json:"isDocker"`
}

type HealthIssue struct {
	Source  string `json:"source"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

type SonarrSeries struct {
	ID         int                    `json:"id"`
	Title      string                 `json:"title"`
	Year       int                    `json:"year"`
	Status     string                 `json:"status"`
	Monitored  bool                   `json:"monitored"`
	Path       string                 `json:"path"`
	Statistics SonarrSeriesStatistics `json:"statistics"`
}

type SonarrSeriesStatistics struct {
	EpisodeFileCount int `json:"episodeFileCount"`
	EpisodeCount     int `json:"episodeCount"`
}

type SonarrRootFolder struct {
	ID         int    `json:"id"`
	Path       string `json:"path"`
	Accessible bool   `json:"accessible"`
	FreeSpace  int64  `json:"freeSpace"`
}

type SonarrQueueItem struct {
	ID                      int    `json:"id"`
	Title                   string `json:"title"`
	Status                  string `json:"status"`
	Size                    int64  `json:"size"`
	SizeLeft                int64  `json:"sizeleft"`
	EstimatedCompletionTime string `json:"estimatedCompletionTime"`
	ErrorMessage            string `json:"errorMessage"`
}

type SonarrQueue struct {
	TotalRecords int               `json:"totalRecords"`
	Records      []SonarrQueueItem `json:"records"`
}

type SonarrProvider struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Enable         bool   `json:"enable"`
	Implementation string `json:"implementation"`
	Protocol       string `json:"protocol"`
}

func NewSonarrClient(baseURL, apiKey string) (*SonarrClient, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("Sonarr URL must be an absolute HTTP or HTTPS URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("Sonarr URL must use HTTP or HTTPS")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("Sonarr URL must not contain credentials, a query, or a fragment")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("Sonarr API key is required")
	}

	return &SonarrClient{
		baseURL: strings.TrimRight(parsed.String(), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (c *SonarrClient) SystemStatus(ctx context.Context) (SystemStatus, error) {
	var status SystemStatus
	if err := c.get(ctx, "/system/status", &status); err != nil {
		return SystemStatus{}, err
	}
	return status, nil
}

func (c *SonarrClient) Health(ctx context.Context) ([]HealthIssue, error) {
	var issues []HealthIssue
	if err := c.get(ctx, "/health", &issues); err != nil {
		return nil, err
	}
	return issues, nil
}

func (c *SonarrClient) Series(ctx context.Context) ([]SonarrSeries, error) {
	var items []SonarrSeries
	if err := c.get(ctx, "/series", &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *SonarrClient) RootFolders(ctx context.Context) ([]SonarrRootFolder, error) {
	var items []SonarrRootFolder
	if err := c.get(ctx, "/rootfolder", &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *SonarrClient) Queue(ctx context.Context) (SonarrQueue, error) {
	var result SonarrQueue
	if err := c.get(ctx, "/queue?page=1&pageSize=100", &result); err != nil {
		return SonarrQueue{}, err
	}
	return result, nil
}

func (c *SonarrClient) Indexers(ctx context.Context) ([]SonarrProvider, error) {
	var items []SonarrProvider
	if err := c.get(ctx, "/indexer", &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *SonarrClient) DownloadClients(ctx context.Context) ([]SonarrProvider, error) {
	var items []SonarrProvider
	if err := c.get(ctx, "/downloadclient", &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *SonarrClient) SeriesByID(ctx context.Context, id int) (SonarrSeries, error) {
	var item SonarrSeries
	if err := c.get(ctx, "/series/"+strconv.Itoa(id), &item); err != nil {
		return SonarrSeries{}, err
	}
	return item, nil
}

func (c *SonarrClient) UpdateSeriesMonitored(ctx context.Context, id int, monitored bool) error {
	path := "/series/" + strconv.Itoa(id)
	var current map[string]json.RawMessage
	if err := c.request(ctx, http.MethodGet, path, nil, &current); err != nil {
		return err
	}
	value, err := json.Marshal(monitored)
	if err != nil {
		return err
	}
	current["monitored"] = value
	body, err := json.Marshal(current)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPut, path, bytes.NewReader(body), nil)
}

func (c *SonarrClient) AddRootFolder(ctx context.Context, path string) (SonarrRootFolder, error) {
	body, err := json.Marshal(map[string]string{"path": path})
	if err != nil {
		return SonarrRootFolder{}, err
	}
	var result SonarrRootFolder
	if err := c.request(ctx, http.MethodPost, "/rootfolder", bytes.NewReader(body), &result); err != nil {
		return SonarrRootFolder{}, err
	}
	return result, nil
}

func (c *SonarrClient) DeleteSeries(ctx context.Context, id int, deleteFiles bool) error {
	path := "/series/" + strconv.Itoa(id) + "?deleteFiles=" + strconv.FormatBool(deleteFiles)
	return c.request(ctx, http.MethodDelete, path, nil, nil)
}

func (c *SonarrClient) DeleteConfigResource(ctx context.Context, resource string, id int) error {
	var endpoint string
	switch resource {
	case "root-folder":
		endpoint = "/rootfolder/"
	case "indexer":
		endpoint = "/indexer/"
	case "download-client":
		endpoint = "/downloadclient/"
	default:
		return fmt.Errorf("unsupported Sonarr resource %q", resource)
	}
	return c.request(ctx, http.MethodDelete, endpoint+strconv.Itoa(id), nil, nil)
}

func (c *SonarrClient) get(ctx context.Context, path string, result any) error {
	return c.request(ctx, http.MethodGet, path, nil, result)
}

// RequestJSON sends an app-specific request under Sonarr's API v3 prefix.
func (c *SonarrClient) RequestJSON(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	return c.request(ctx, method, path, body, output)
}

func (c *SonarrClient) request(ctx context.Context, method, path string, body io.Reader, result any) error {
	endpoint := c.baseURL + "/api/v3" + path
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("could not create Sonarr request: %w", err)
	}
	request.Header.Set("X-Api-Key", c.apiKey)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("could not reach Sonarr: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("Sonarr returned HTTP %s", response.Status)
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 32<<20)).Decode(result); err != nil {
		return fmt.Errorf("could not read Sonarr response: %w", err)
	}
	return nil
}
