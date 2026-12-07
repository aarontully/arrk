package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func listOtherResource(service string, args []string) error {
	if service == "seerr" && len(args) > 0 && strings.EqualFold(args[0], "requests") {
		return listSeerrRequests(args[1:])
	}
	if len(args) != 1 {
		return fmt.Errorf("usage: arrk %s list RESOURCE", service)
	}
	resource := strings.ToLower(args[0])
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	paths := map[string]string{}
	switch service {
	case "prowlarr":
		paths = map[string]string{
			"indexers": "/indexer", "applications": "/applications", "apps": "/applications",
			"download-clients": "/downloadclient", "tags": "/tag", "logs": "/log?page=1&pageSize=100",
			"tasks": "/system/task", "events": "/history?page=1&pageSize=100", "history": "/history?page=1&pageSize=100", "updates": "/update",
			"settings": "/config/host", "indexer-status": "/indexerstatus",
		}
		if resource == "indexer-schemas" {
			paths[resource] = "/indexer/schema"
		}
		if resource == "application-schemas" {
			paths[resource] = "/applications/schema"
		}
		if resource == "download-client-schemas" {
			paths[resource] = "/downloadclient/schema"
		}
	case "seerr":
		paths = map[string]string{
			"requests": "/request?take=100&skip=0", "users": "/user?take=100&skip=0",
			"issues": "/issue?take=100&skip=0", "settings": "/settings/main",
		}
	case "plex":
		paths = map[string]string{"libraries": "/library/sections", "sections": "/library/sections", "recent": "/library/recentlyAdded?X-Plex-Container-Start=0&X-Plex-Container-Size=50"}
	}
	path, ok := paths[resource]
	if !ok {
		return fmt.Errorf("unknown %s list resource %q", serviceDisplayName(service), resource)
	}
	var result any
	if service == "prowlarr" && resource == "settings" {
		var settings any
		if err := getArrResource(context.Background(), client, "/config/host", &settings); err != nil {
			return err
		}
		return printSanitizedJSON(settings)
	}
	if err := getArrResource(context.Background(), client, path, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func showOtherResource(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: arrk SERVICE show RESOURCE ID")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	var path string
	switch service {
	case "prowlarr":
		resources := map[string]string{"indexer": "indexer", "application": "applications", "app": "applications", "download-client": "downloadclient"}
		if endpoint, ok := resources[resource]; ok {
			path = fmt.Sprintf("/%s/%d", endpoint, id)
		}
	case "seerr":
		if resource == "request" {
			path = fmt.Sprintf("/request/%d", id)
		}
		if resource == "movie" {
			path = fmt.Sprintf("/movie/%d", id)
		}
		if resource == "series" || resource == "tv" {
			path = fmt.Sprintf("/tv/%d", id)
		}
	case "plex":
		if resource == "item" || resource == "media" {
			path = fmt.Sprintf("/library/metadata/%d", id)
		}
	}
	if path == "" {
		return fmt.Errorf("%s show does not support %s", serviceDisplayName(service), resource)
	}
	var result any
	if err := getArrResource(context.Background(), client, path, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func searchOtherResource(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: arrk SERVICE search QUERY")
	}
	service := strings.ToLower(args[0])
	if service == "seerr" {
		return searchSeerr(args[1:])
	}
	query := strings.TrimSpace(strings.Join(args[1:], " "))
	if query == "" {
		return errors.New("search query cannot be empty")
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	var path string
	switch service {
	case "prowlarr":
		path = "/search?query=" + url.QueryEscape(query)
	case "plex":
		path = "/search?query=" + url.QueryEscape(query)
	default:
		return fmt.Errorf("search is not available for %s", serviceDisplayName(service))
	}
	var result any
	if err := getArrResource(context.Background(), client, path, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func searchSeerr(args []string) error {
	jsonOutput := false
	queryParts := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			return fmt.Errorf("unknown Seerr search option %q; use --json for full JSON output", arg)
		}
		queryParts = append(queryParts, arg)
	}
	query := strings.TrimSpace(strings.Join(queryParts, " "))
	if query == "" {
		return errors.New("usage: arrk seerr search QUERY [--json]")
	}
	client, err := loadArrRequester("seerr")
	if err != nil {
		return err
	}
	// Seerr rejects form-style '+' space encoding; encode spaces as %20.
	seerrQuery := strings.ReplaceAll(url.QueryEscape(query), "+", "%20")
	var result map[string]any
	if err := getArrResource(context.Background(), client, "/search?query="+seerrQuery+"&page=1", &result); err != nil {
		return err
	}
	if jsonOutput {
		return printSanitizedJSON(result)
	}
	return printSeerrSearchTable(result)
}

func printSeerrSearchTable(response map[string]any) error {
	results, _ := response["results"].([]any)
	rows := make([]map[string]any, 0, len(results))
	for _, value := range results {
		item, ok := value.(map[string]any)
		if !ok {
			continue
		}
		mediaType := strings.ToLower(firstString(item["mediaType"]))
		if mediaType == "movie" || mediaType == "tv" {
			rows = append(rows, item)
		}
	}
	fmt.Printf("Seerr search: %d movie/TV result(s)\n", len(rows))
	if len(rows) == 0 {
		fmt.Println("No requestable movie or TV results found.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "TYPE\tTMDB ID\tTITLE\tYEAR\tMEDIA STATUS")
	for _, item := range rows {
		title := firstString(item["title"], item["name"])
		if title == "" {
			title = "(untitled)"
		}
		title = truncateSeerrSearchTitle(title, 48)
		date := firstString(item["releaseDate"], item["firstAirDate"])
		year := "—"
		if len(date) >= 4 {
			year = date[:4]
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n", strings.ToUpper(firstString(item["mediaType"])), int64(numberValue(item["id"])), title, year, seerrSearchMediaStatus(item["mediaInfo"]))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Println("Use the TMDB ID and TYPE with `arrk seerr add request`.")
	return nil
}

func truncateSeerrSearchTitle(title string, maxRunes int) string {
	runes := []rune(title)
	if len(runes) <= maxRunes {
		return title
	}
	return string(runes[:maxRunes-1]) + "…"
}

func seerrSearchMediaStatus(value any) string {
	mediaInfo, ok := value.(map[string]any)
	if !ok {
		return "Not tracked"
	}
	switch int(numberValue(mediaInfo["status"])) {
	case 2:
		return "Pending"
	case 3:
		return "Processing"
	case 4:
		return "Partially available"
	case 5:
		return "Available"
	case 6:
		return "Deleted"
	default:
		return "Not available"
	}
}

func triggerPlexResource(args []string) error {
	if len(args) != 3 || strings.ToLower(args[0]) != "scan" || strings.ToLower(args[1]) != "library" {
		return errors.New("usage: arrk plex trigger scan library ID")
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	client, err := loadArrRequester("plex")
	if err != nil {
		return err
	}
	if err := client.RequestJSON(context.Background(), "POST", fmt.Sprintf("/library/sections/%d/refresh", id), nil, nil); err != nil {
		return err
	}
	fmt.Printf("Started Plex library scan for section %d.\n", id)
	return nil
}

func updateSeerrRequest(args []string) error {
	if len(args) != 4 || strings.ToLower(args[1]) != "request" || !strings.HasPrefix(args[3], "--status=") {
		return errors.New("usage: arrk seerr update request ID --status=approve|decline")
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	status := strings.TrimPrefix(args[3], "--status=")
	if status != "approve" && status != "decline" {
		return errors.New("request status must be approve or decline")
	}
	client, err := loadArrRequester("seerr")
	if err != nil {
		return err
	}
	var result any
	if err := client.RequestJSON(context.Background(), "POST", fmt.Sprintf("/request/%d/%s", id, status), nil, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func addSeerrRequest(args []string) error {
	if len(args) < 2 || strings.ToLower(args[1]) != "request" {
		return errors.New("usage: arrk seerr add request {movie|tv} --media-id ID [--tvdb-id ID] [--seasons LIST] [--4k]")
	}
	if len(args) < 4 {
		return errors.New("usage: arrk seerr add request {movie|tv} --media-id ID [options]")
	}
	mediaType := strings.ToLower(args[2])
	if mediaType != "movie" && mediaType != "tv" {
		return errors.New("Seerr request type must be movie or tv")
	}
	var mediaID, tvdbID int
	var err error
	var seasons string
	is4k := false
	for i := 3; i < len(args); i++ {
		arg := args[i]
		if arg == "--4k" {
			is4k = true
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if !hasValue && i+1 < len(args) {
			i++
			value = args[i]
		}
		switch name {
		case "--media-id":
			mediaID, err = strconv.Atoi(value)
		case "--tvdb-id":
			tvdbID, err = strconv.Atoi(value)
		case "--seasons":
			seasons = value
		default:
			return fmt.Errorf("unknown request option %q", name)
		}
		if err != nil {
			return fmt.Errorf("invalid value for %s", name)
		}
	}
	if mediaID <= 0 {
		return errors.New("--media-id must be a positive TMDB id")
	}
	payload := map[string]any{"mediaType": mediaType, "mediaId": mediaID, "is4k": is4k}
	if tvdbID > 0 {
		payload["tvdbId"] = tvdbID
	}
	if seasons != "" {
		selected := []int{}
		for _, raw := range strings.Split(seasons, ",") {
			n, convErr := strconv.Atoi(strings.TrimSpace(raw))
			if convErr != nil || n < 0 {
				return errors.New("--seasons must be comma-separated non-negative season numbers")
			}
			selected = append(selected, n)
		}
		payload["seasons"] = selected
	}
	client, err := loadArrRequester("seerr")
	if err != nil {
		return err
	}
	var result any
	if err := client.RequestJSON(context.Background(), "POST", "/request", payload, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}
