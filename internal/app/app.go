package app

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aarontully/arrk/internal/connection"
	"golang.org/x/term"
)

type savedConfig struct {
	URL          string `json:"url,omitempty"`
	APIKey       string `json:"api_key,omitempty"`
	Token        string `json:"token,omitempty"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	SonarrURL    string `json:"sonarr_url,omitempty"` // legacy config.json support
	SonarrAPIKey string `json:"sonarr_api_key,omitempty"`
}

func setup(args []string) error {
	if len(args) == 0 || !supportedService(args[0]) {
		return errors.New("usage: arrk SERVICE setup (supported: sonarr, radarr, prowlarr, seerr, plex, nzbget)")
	}
	service := strings.ToLower(args[0])
	flags := flag.NewFlagSet("setup "+service, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var baseURL, apiKey string
	var token, username, password string
	flags.StringVar(&baseURL, "Url", "", "Sonarr URL")
	flags.StringVar(&baseURL, "url", "", "Sonarr URL")
	flags.StringVar(&apiKey, "Api", "", "Sonarr API key")
	flags.StringVar(&apiKey, "api", "", "Sonarr API key")
	flags.StringVar(&token, "Token", "", "Plex token")
	flags.StringVar(&token, "token", "", "Plex token")
	flags.StringVar(&username, "Username", "", "NZBGet username")
	flags.StringVar(&username, "username", "", "NZBGet username")
	flags.StringVar(&password, "Password", "", "NZBGet password")
	flags.StringVar(&password, "password", "", "NZBGet password")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return fmt.Errorf("usage: arrk %s setup [-Url URL] [-Api API_KEY] [-Token TOKEN] [-Username USER] [-Password PASSWORD]", service)
	}
	needsAPI := service == "sonarr" || service == "radarr" || service == "prowlarr" || service == "seerr"
	needsToken := service == "plex"
	needsNzbPassword := service == "nzbget"
	needsInput := baseURL == "" || (needsAPI && apiKey == "") || (needsToken && token == "") || (needsNzbPassword && (username == "" || password == ""))
	if needsInput && !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("setup needs a terminal for any values not supplied as flags")
	}
	if baseURL == "" {
		in := bufio.NewReader(os.Stdin)
		fmt.Printf("%s URL: ", serviceDisplayName(service))
		value, err := in.ReadString('\n')
		if err != nil && err != io.EOF {
			return fmt.Errorf("could not read %s URL: %w", serviceDisplayName(service), err)
		}
		baseURL = strings.TrimSpace(value)
	}
	if needsAPI && apiKey == "" {
		fmt.Printf("%s API key: ", serviceDisplayName(service))
		apiKeyBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("could not read %s API key: %w", serviceDisplayName(service), err)
		}
		apiKey = string(apiKeyBytes)
	}
	if needsToken && token == "" {
		fmt.Print("Plex token: ")
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("could not read Plex token: %w", err)
		}
		token = string(value)
	}
	if needsNzbPassword {
		if username == "" {
			fmt.Print("NZBGet username: ")
			value, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil && err != io.EOF {
				return fmt.Errorf("could not read NZBGet username: %w", err)
			}
			username = strings.TrimSpace(value)
		}
		if password == "" {
			fmt.Print("NZBGet password (leave blank if authentication is disabled): ")
			value, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Println()
			if err != nil {
				return fmt.Errorf("could not read NZBGet password: %w", err)
			}
			password = string(value)
		}
	}
	apiKey = strings.TrimSpace(apiKey)
	token = strings.TrimSpace(token)
	username = strings.TrimSpace(username)
	if !strings.Contains(baseURL, "://") {
		baseURL = "http://" + baseURL
	}
	if err := validateServiceConfig(service, baseURL, apiKey, token, username, password); err != nil {
		return err
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not locate the user config directory: %w", err)
	}
	configs, err := readAllServiceConfigs(configDir)
	if err != nil {
		return fmt.Errorf("could not read existing arrk configuration: %w", err)
	}
	configs[service] = savedConfig{URL: baseURL, APIKey: apiKey, Token: token, Username: username, Password: password}
	configPath, err := writeUnifiedConfig(configDir, configs)
	if err != nil {
		return err
	}
	fmt.Printf("%s configuration saved to %s.\n", serviceDisplayName(service), configPath)
	return nil
}

func consolidateConfig(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: arrk config")
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not locate the user config directory: %w", err)
	}
	configs, err := readAllServiceConfigs(configDir)
	if err != nil {
		return fmt.Errorf("could not read existing arrk configuration: %w", err)
	}
	path, err := writeUnifiedConfig(configDir, configs)
	if err != nil {
		return err
	}
	fmt.Printf("Unified configuration saved to %s.\n", path)
	return nil
}

func writeUnifiedConfig(configDir string, configs map[string]savedConfig) (string, error) {
	configPath := filepath.Join(configDir, "arrk", "config.json")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o700); err != nil {
		return "", fmt.Errorf("could not create arrk config directory: %w", err)
	}
	data, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return "", err
	}
	tempPath := configPath + ".tmp"
	if err := os.WriteFile(tempPath, append(data, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("could not save arrk config: %w", err)
	}
	if err := os.Chmod(tempPath, 0o600); err != nil {
		return "", fmt.Errorf("could not secure arrk config permissions: %w", err)
	}
	if err := os.Rename(tempPath, configPath); err != nil {
		return "", fmt.Errorf("could not install arrk config: %w", err)
	}
	if err := os.Chmod(configPath, 0o600); err != nil {
		return "", fmt.Errorf("could not secure arrk config permissions: %w", err)
	}
	return configPath, nil
}

func runDoctor(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: arrk doctor")
	}
	configured, err := configuredServices()
	if err != nil {
		return fmt.Errorf("could not find configured services: %w", err)
	}
	if len(configured) == 0 {
		return errors.New("no services configured; run arrk setup SERVICE first")
	}
	fmt.Printf("Doctor: checking %d configured service(s).\n", len(configured))
	failures := 0
	for i, service := range configured {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("[%s]\n", serviceDisplayName(service))
		if err := runServiceCheck(service); err != nil {
			fmt.Printf("Check failed: %v\n", err)
			failures++
		}
	}
	if failures > 0 {
		return fmt.Errorf("doctor could not check %d service(s)", failures)
	}
	return nil
}

func runCheck(args []string) error {
	if len(args) != 1 || !supportedService(args[0]) {
		return errors.New("usage: arrk SERVICE check (supported: sonarr, radarr, prowlarr, seerr, plex, nzbget)")
	}
	return runServiceCheck(strings.ToLower(args[0]))
}

func appLabel(status connection.SystemStatus) string {
	return appLabelFor(status, "Sonarr")
}

func appLabelFor(status connection.SystemStatus, fallback string) string {
	if status.InstanceName != "" {
		return status.InstanceName
	}
	if status.AppName != "" {
		return status.AppName
	}
	return fallback
}
