package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aarontully/arrk/internal/connection"
)

type arrRequester interface {
	RequestJSON(context.Context, string, string, any, any) error
}

func newArrRequester(service string, config savedConfig) (arrRequester, error) {
	switch service {
	case "sonarr":
		return connection.NewSonarrClient(config.URL, config.APIKey)
	case "radarr":
		return connection.NewRadarrClient(config.URL, config.APIKey)
	case "prowlarr":
		return connection.NewProwlarrClient(config.URL, config.APIKey)
	case "seerr":
		return connection.NewSeerrClient(config.URL, config.APIKey)
	case "plex":
		return connection.NewPlexClient(config.URL, config.Token)
	default:
		return nil, fmt.Errorf("%s management commands are not available yet", serviceDisplayName(service))
	}
}

func loadArrRequester(service string) (arrRequester, error) {
	config, err := serviceConfig(service)
	if err != nil {
		return nil, err
	}
	return newArrRequester(service, config)
}

func getArrResource(ctx context.Context, client arrRequester, path string, result any) error {
	if err := client.RequestJSON(ctx, "GET", path, nil, result); err != nil {
		return fmt.Errorf("could not read %s: %w", path, err)
	}
	return nil
}

func printSanitizedJSON(value any) error {
	sanitized := sanitizeValue(value)
	data, err := json.MarshalIndent(sanitized, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func sanitizeValue(value any) any {
	switch value := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(value))
		fieldName := strings.ToLower(fmt.Sprint(mapField(value, "name")))
		for key, nested := range value {
			lower := strings.ToLower(key)
			if isSensitiveKey(lower) || (lower == "value" && isSensitiveKey(fieldName)) {
				result[key] = "[redacted]"
			} else {
				result[key] = sanitizeValue(nested)
			}
		}
		return result
	case []any:
		result := make([]any, len(value))
		for i, nested := range value {
			result[i] = sanitizeValue(nested)
		}
		return result
	default:
		return value
	}
}

func mapField(value map[string]any, wanted string) any {
	for key, field := range value {
		if strings.EqualFold(key, wanted) {
			return field
		}
	}
	return nil
}

func isSensitiveKey(key string) bool {
	for _, part := range []string{"apikey", "api-key", "password", "passwd", "token", "secret", "credential", "cookie", "privatekey", "private-key", "downloadurl", "magneturl", "nzburl", "torrenturl"} {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}
