package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aarontully/arrk/internal/connection"
	sonarrdoctor "github.com/aarontully/arrk/internal/doctor/sonarr"
)

var services = []string{"sonarr", "radarr", "prowlarr", "seerr", "plex", "nzbget"}

func supportedService(name string) bool {
	name = strings.ToLower(name)
	for _, service := range services {
		if name == service {
			return true
		}
	}
	return false
}

func serviceDisplayName(service string) string {
	switch service {
	case "sonarr":
		return "Sonarr"
	case "radarr":
		return "Radarr"
	case "prowlarr":
		return "Prowlarr"
	case "seerr":
		return "Seerr"
	case "plex":
		return "Plex"
	case "nzbget":
		return "NZBGet"
	default:
		return service
	}
}

func validateServiceConfig(service, baseURL, apiKey, token, username, password string) error {
	switch service {
	case "sonarr":
		_, err := connection.NewSonarrClient(baseURL, apiKey)
		return err
	case "radarr":
		_, err := connection.NewRadarrClient(baseURL, apiKey)
		return err
	case "prowlarr":
		_, err := connection.NewProwlarrClient(baseURL, apiKey)
		return err
	case "seerr":
		_, err := connection.NewSeerrClient(baseURL, apiKey)
		return err
	case "plex":
		_, err := connection.NewPlexClient(baseURL, token)
		return err
	case "nzbget":
		_, err := connection.NewNZBGetClient(baseURL, username, password)
		return err
	default:
		return fmt.Errorf("unsupported service %q", service)
	}
}

func loadServiceConfig(service string) (savedConfig, bool, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return savedConfig{}, false, err
	}
	configs, err := readAllServiceConfigs(configDir)
	if err != nil {
		return savedConfig{}, false, err
	}
	config, configured := configs[strings.ToLower(service)]
	return config, configured, nil
}

func readAllServiceConfigs(configDir string) (map[string]savedConfig, error) {
	configs := make(map[string]savedConfig, len(services))
	arrkDir := filepath.Join(configDir, "arrk")
	sharedPath := filepath.Join(arrkDir, "config.json")
	data, err := os.ReadFile(sharedPath)
	loadLegacyFiles := errors.Is(err, os.ErrNotExist)
	if err == nil {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("could not read shared arrk config: %w", err)
		}
		if _, isLegacy := raw["sonarr_url"]; isLegacy {
			loadLegacyFiles = true
			var legacy savedConfig
			if err := json.Unmarshal(data, &legacy); err != nil {
				return nil, fmt.Errorf("could not read legacy Sonarr config: %w", err)
			}
			configs["sonarr"] = savedConfig{URL: legacy.SonarrURL, APIKey: legacy.SonarrAPIKey}
		} else {
			loadLegacyFiles = len(raw) == 0
			for service, encoded := range raw {
				if !supportedService(service) {
					continue
				}
				var config savedConfig
				if err := json.Unmarshal(encoded, &config); err != nil {
					return nil, fmt.Errorf("could not read %s config in shared arrk file: %w", service, err)
				}
				configs[service] = config
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if loadLegacyFiles {
		for _, service := range services {
			if _, exists := configs[service]; exists {
				continue
			}
			path := filepath.Join(arrkDir, service+".json")
			serviceData, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("could not read %s config: %w", service, err)
			}
			var config savedConfig
			if err := json.Unmarshal(serviceData, &config); err != nil {
				return nil, fmt.Errorf("could not read %s config: %w", service, err)
			}
			configs[service] = config
		}
	}
	return configs, nil
}

func serviceConfig(service string) (savedConfig, error) {
	config, configured, err := loadServiceConfig(service)
	if err != nil {
		return savedConfig{}, err
	}
	if service == "sonarr" {
		if v := os.Getenv("ARRK_SONARR_URL"); v != "" {
			config.URL = v
		}
		if v := os.Getenv("ARRK_SONARR_API_KEY"); v != "" {
			config.APIKey = v
		}
		configured = config.URL != "" || config.APIKey != ""
	}
	if !configured {
		return savedConfig{}, fmt.Errorf("%s is not set up; run arrk setup %s", serviceDisplayName(service), service)
	}
	return config, nil
}

func runServiceCheck(service string) error {
	config, err := serviceConfig(service)
	if err != nil {
		return err
	}
	if err := validateServiceConfig(service, config.URL, config.APIKey, config.Token, config.Username, config.Password); err != nil {
		return err
	}
	ctx := context.Background()
	switch service {
	case "sonarr":
		client, _ := connection.NewSonarrClient(config.URL, config.APIKey)
		report, err := sonarrdoctor.Check(ctx, client)
		if err != nil {
			return err
		}
		fmt.Printf("%s %s is reachable.\n", appLabel(report.Status), report.Status.Version)
		printHealth(report.Health)
	case "radarr":
		client, _ := connection.NewRadarrClient(config.URL, config.APIKey)
		status, err := client.SystemStatus(ctx)
		if err != nil {
			return fmt.Errorf("Radarr status check failed: %w", err)
		}
		health, err := client.Health(ctx)
		if err != nil {
			return fmt.Errorf("Radarr health check failed: %w", err)
		}
		fmt.Printf("%s %s is reachable.\n", appLabelFor(status, "Radarr"), status.Version)
		printHealth(health)
	case "prowlarr":
		client, _ := connection.NewProwlarrClient(config.URL, config.APIKey)
		status, err := client.SystemStatus(ctx)
		if err != nil {
			return fmt.Errorf("Prowlarr status check failed: %w", err)
		}
		health, err := client.Health(ctx)
		if err != nil {
			return fmt.Errorf("Prowlarr health check failed: %w", err)
		}
		fmt.Printf("%s %s is reachable.\n", appLabelFor(status, "Prowlarr"), status.Version)
		printHealth(health)
	case "seerr":
		client, _ := connection.NewSeerrClient(config.URL, config.APIKey)
		status, err := client.Status(ctx)
		if err != nil {
			return err
		}
		if status.Version != "" {
			fmt.Printf("Seerr %s is reachable.\n", status.Version)
		} else {
			fmt.Println("Seerr is reachable.")
		}
	case "plex":
		client, _ := connection.NewPlexClient(config.URL, config.Token)
		info, err := client.Info(ctx)
		if err != nil {
			return err
		}
		name := info.MediaContainer.FriendlyName
		if name == "" {
			name = "Plex"
		}
		fmt.Printf("%s %s is reachable.\n", name, info.MediaContainer.Version)
	case "nzbget":
		client, _ := connection.NewNZBGetClient(config.URL, config.Username, config.Password)
		if _, err := client.Status(ctx); err != nil {
			return err
		}
		version, err := client.Version(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("NZBGet %s is reachable.\n", version)
	}
	return nil
}

func printHealth(issues []connection.HealthIssue) {
	if len(issues) == 0 {
		fmt.Println("Health: no issues reported.")
		return
	}
	fmt.Printf("Health: %d issue(s) reported.\n", len(issues))
	for _, issue := range issues {
		kind := issue.Type
		if kind == "" {
			kind = "notice"
		}
		if issue.Source != "" {
			fmt.Printf("- %s [%s]: %s\n", kind, issue.Source, issue.Message)
		} else {
			fmt.Printf("- %s: %s\n", kind, issue.Message)
		}
	}
}

func configuredServices() ([]string, error) {
	var result []string
	for _, service := range services {
		_, configured, err := loadServiceConfig(service)
		if err != nil {
			return nil, err
		}
		if configured {
			result = append(result, service)
		}
	}
	if (os.Getenv("ARRK_SONARR_URL") != "" || os.Getenv("ARRK_SONARR_API_KEY") != "") && !contains(result, "sonarr") {
		result = append([]string{"sonarr"}, result...)
	}
	return result, nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
