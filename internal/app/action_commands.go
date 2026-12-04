package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func addResource(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: arrk SERVICE add {movie|series} [options]")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service != "sonarr" && service != "radarr" {
		return fmt.Errorf("media additions are not supported for %s", serviceDisplayName(service))
	}
	var tmdbID, tvdbID, qualityID, languageID int
	var rootFolder string
	var monitored, search bool
	flags := flag.NewFlagSet("add "+service+" "+resource, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.IntVar(&tmdbID, "tmdb-id", 0, "TMDB movie id")
	flags.IntVar(&tvdbID, "tvdb-id", 0, "TVDB series id")
	flags.IntVar(&qualityID, "quality-profile", 0, "quality profile id")
	flags.IntVar(&languageID, "language-profile", 0, "language profile id")
	flags.StringVar(&rootFolder, "root-folder", "", "root folder path")
	flags.BoolVar(&monitored, "monitored", true, "monitor the new item")
	flags.BoolVar(&search, "search", false, "search for missing releases after adding")
	if err := flags.Parse(args[2:]); err != nil || flags.NArg() != 0 {
		return errors.New("invalid add options")
	}
	if qualityID <= 0 || rootFolder == "" {
		return errors.New("--quality-profile and --root-folder are required")
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch {
	case service == "radarr" && resource == "movie":
		if tmdbID <= 0 {
			return errors.New("Radarr add movie requires --tmdb-id")
		}
		var matches []map[string]any
		term := url.QueryEscape(fmt.Sprintf("tmdb:%d", tmdbID))
		if err := getArrResource(ctx, client, "/movie/lookup?term="+term, &matches); err != nil {
			return err
		}
		if len(matches) == 0 {
			return fmt.Errorf("Radarr found no movie for TMDB id %d", tmdbID)
		}
		movie := matches[0]
		movie["qualityProfileId"], movie["rootFolderPath"], movie["monitored"] = qualityID, rootFolder, monitored
		movie["addOptions"] = map[string]any{"searchForMovie": search}
		var added map[string]any
		if err := client.RequestJSON(ctx, "POST", "/movie", movie, &added); err != nil {
			return fmt.Errorf("could not add movie to Radarr: %w", err)
		}
		return printSanitizedJSON(added)
	case service == "sonarr" && resource == "series":
		if tvdbID <= 0 {
			return errors.New("Sonarr add series requires --tvdb-id")
		}
		var matches []map[string]any
		term := url.QueryEscape(fmt.Sprintf("tvdb:%d", tvdbID))
		if err := getArrResource(ctx, client, "/series/lookup?term="+term, &matches); err != nil {
			return err
		}
		if len(matches) == 0 {
			return fmt.Errorf("Sonarr found no series for TVDB id %d", tvdbID)
		}
		series := matches[0]
		series["qualityProfileId"], series["rootFolderPath"], series["monitored"] = qualityID, rootFolder, monitored
		if languageID > 0 {
			series["languageProfileId"] = languageID
		}
		title := fmt.Sprint(series["title"])
		series["path"] = strings.TrimRight(rootFolder, "/") + "/" + title
		series["seasonFolder"] = true
		series["addOptions"] = map[string]any{"searchForMissingEpisodes": search}
		var added map[string]any
		if err := client.RequestJSON(ctx, "POST", "/series", series, &added); err != nil {
			return fmt.Errorf("could not add series to Sonarr: %w", err)
		}
		return printSanitizedJSON(added)
	default:
		return errors.New("supported additions: arrk radarr add movie --tmdb-id ID; arrk sonarr add series --tvdb-id ID")
	}
}

func configureArrResource(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: arrk SERVICE configure {root-folder|tag|indexer|application|download-client} ...")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service != "sonarr" && service != "radarr" && service != "prowlarr" {
		return fmt.Errorf("configuration changes are not supported for %s", serviceDisplayName(service))
	}
	if service == "prowlarr" && resource == "root-folder" {
		return errors.New("Prowlarr does not manage root folders")
	}
	if resource == "application" && service != "prowlarr" {
		return errors.New("applications are Prowlarr-specific")
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	ctx := context.Background()
	var method, endpoint string
	var payload any
	switch resource {
	case "root-folder":
		if len(args) != 3 {
			return errors.New("usage: arrk SERVICE configure root-folder PATH")
		}
		method, endpoint, payload = "POST", "/rootfolder", map[string]string{"path": args[2]}
	case "tag":
		if len(args) != 3 {
			return errors.New("usage: arrk SERVICE configure tag LABEL")
		}
		method, endpoint, payload = "POST", "/tag", map[string]string{"label": args[2]}
	case "indexer", "application", "download-client":
		file, err := optionValue(args[2:], "--json")
		if err != nil {
			return err
		}
		payload, err = readJSONObject(file)
		if err != nil {
			return err
		}
		path := "indexer"
		if resource == "application" {
			path = "applications"
		}
		if resource == "download-client" {
			path = "downloadclient"
		}
		method, endpoint = "POST", "/"+path
	default:
		return errors.New("supported configuration: root-folder, tag, indexer, application, download-client")
	}
	var result any
	if err := client.RequestJSON(ctx, method, endpoint, payload, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func updateArrResource(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: arrk SERVICE update RESOURCE ID [--monitored=BOOL|--enabled=BOOL|--label TEXT|--json FILE]")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service != "sonarr" && service != "radarr" && service != "prowlarr" {
		return fmt.Errorf("resource updates are not supported for %s", serviceDisplayName(service))
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	path, field := "", ""
	switch resource {
	case "movie":
		if service != "radarr" {
			return errors.New("movie updates are Radarr-specific")
		}
		path, field = fmt.Sprintf("/movie/%d", id), "monitored"
	case "series":
		if service != "sonarr" {
			return errors.New("series updates are Sonarr-specific")
		}
		path, field = fmt.Sprintf("/series/%d", id), "monitored"
	case "collection":
		if service != "radarr" {
			return errors.New("collections are Radarr-specific")
		}
		path, field = fmt.Sprintf("/collection/%d", id), "monitored"
	case "indexer":
		path, field = fmt.Sprintf("/indexer/%d", id), "enable"
	case "download-client":
		path, field = fmt.Sprintf("/downloadclient/%d", id), "enable"
	case "application":
		if service != "prowlarr" {
			return errors.New("applications are Prowlarr-specific")
		}
		path, field = fmt.Sprintf("/applications/%d", id), "enable"
	case "tag":
		path, field = fmt.Sprintf("/tag/%d", id), "label"
	default:
		return errors.New("supported updates: movie/series/collection monitoring, indexer/application/client enablement, tag label, or any resource fields via --json")
	}
	patch := map[string]any{}
	if file, fileErr := optionValue(args[3:], "--json"); fileErr == nil {
		patch, err = readJSONObject(file)
		if err != nil {
			return err
		}
	} else {
		if field == "label" {
			value, valueErr := optionValue(args[3:], "--label")
			if valueErr != nil || strings.TrimSpace(value) == "" {
				return errors.New("set --label TEXT or provide --json FILE")
			}
			patch[field] = strings.TrimSpace(value)
		} else {
			option := "--" + field
			if field == "enable" {
				option = "--enabled"
			}
			value, found, boolErr := boolOption(args[3:], option)
			if boolErr != nil {
				return boolErr
			}
			if !found {
				return fmt.Errorf("set %s=BOOL or provide --json FILE", option)
			}
			patch[field] = value
		}
	}
	if err := updateJSONResource(context.Background(), client, path, patch); err != nil {
		return err
	}
	fmt.Printf("Updated %s %d.\n", resource, id)
	return nil
}

func updateJSONResource(ctx context.Context, client arrRequester, path string, patch map[string]any) error {
	var current map[string]any
	if err := getArrResource(ctx, client, path, &current); err != nil {
		return err
	}
	for key, value := range patch {
		current[key] = value
	}
	return client.RequestJSON(ctx, "PUT", path, current, nil)
}

func deleteArrResource(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: arrk SERVICE delete RESOURCE ID [--delete-files] [--remove-from-client] [--yes]")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service != "sonarr" && service != "radarr" && service != "prowlarr" {
		return fmt.Errorf("resource deletes are not supported for %s", serviceDisplayName(service))
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	deleteFiles, removeFromClient, yes := false, false, false
	for _, arg := range args[3:] {
		switch arg {
		case "--delete-files":
			deleteFiles = true
		case "--remove-from-client":
			removeFromClient = true
		case "--yes", "-y":
			yes = true
		default:
			return fmt.Errorf("unknown delete option %q", arg)
		}
	}
	if deleteFiles && resource != "movie" && resource != "series" {
		return errors.New("--delete-files is only supported for movie and series deletes")
	}
	if removeFromClient && resource != "download" && resource != "queue" {
		return errors.New("--remove-from-client is only supported for download queue entries")
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	ctx := context.Background()
	var path, message string
	var query string
	switch resource {
	case "movie":
		if service != "radarr" {
			return errors.New("movie delete is Radarr-specific")
		}
		path = fmt.Sprintf("/movie/%d?deleteFiles=%t", id, deleteFiles)
		message = fmt.Sprintf("Remove Radarr movie %d%s?", id, filesPrompt(deleteFiles))
	case "series":
		if service != "sonarr" {
			return errors.New("series delete is Sonarr-specific")
		}
		path = fmt.Sprintf("/series/%d?deleteFiles=%t", id, deleteFiles)
		message = fmt.Sprintf("Remove Sonarr series %d%s?", id, filesPrompt(deleteFiles))
	case "download", "queue":
		if deleteFiles {
			return errors.New("--delete-files does not apply to queue entries")
		}
		path, query = fmt.Sprintf("/queue/%d", id), fmt.Sprintf("?removeFromClient=%t&blocklist=false&skipRedownload=false", removeFromClient)
		message = fmt.Sprintf("Remove download queue item %d (remove from download client: %t)?", id, removeFromClient)
	case "indexer":
		path, message = fmt.Sprintf("/indexer/%d", id), fmt.Sprintf("Remove %s indexer %d?", serviceDisplayName(service), id)
	case "download-client":
		path, message = fmt.Sprintf("/downloadclient/%d", id), fmt.Sprintf("Remove %s download client %d?", serviceDisplayName(service), id)
	case "application", "app":
		if service != "prowlarr" {
			return errors.New("applications are Prowlarr-specific")
		}
		path, message = fmt.Sprintf("/applications/%d", id), fmt.Sprintf("Remove %s application %d?", serviceDisplayName(service), id)
	case "root-folder":
		path, message = fmt.Sprintf("/rootfolder/%d", id), fmt.Sprintf("Remove %s root-folder entry %d? Files on disk are kept.", serviceDisplayName(service), id)
	case "tag":
		path, message = fmt.Sprintf("/tag/%d", id), fmt.Sprintf("Remove %s tag %d?", serviceDisplayName(service), id)
	case "blocklist":
		path, message = fmt.Sprintf("/blocklist/%d", id), fmt.Sprintf("Remove %s blocklist entry %d?", serviceDisplayName(service), id)
	default:
		return errors.New("supported deletes: movie, series, download, indexer, download-client, root-folder, tag, blocklist")
	}
	if err := confirmAction(message, yes); err != nil {
		return err
	}
	if err := client.RequestJSON(ctx, "DELETE", path+query, nil, nil); err != nil {
		return err
	}
	fmt.Printf("Deleted %s %d.\n", resource, id)
	return nil
}

func triggerResource(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: arrk SERVICE trigger {search|refresh|scan|task} RESOURCE [ID]")
	}
	service, action := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service == "plex" {
		return triggerPlexResource(args[1:])
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if action == "task" {
		if len(args) != 3 {
			return errors.New("usage: arrk SERVICE trigger task TASK-NAME")
		}
		name := args[2]
		var tasks []map[string]any
		if err := getArrResource(ctx, client, "/system/task", &tasks); err != nil {
			return err
		}
		found := false
		for _, task := range tasks {
			if strings.EqualFold(fmt.Sprint(task["name"]), name) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("no scheduled task named %q", name)
		}
		return postArrCommand(ctx, client, name, nil)
	}
	if len(args) != 4 {
		return errors.New("usage: arrk SERVICE trigger {search|refresh|scan} RESOURCE ID")
	}
	resource := strings.ToLower(args[2])
	id, err := parseID(args[3])
	if err != nil {
		return err
	}
	command, idsKey := "", ""
	switch {
	case service == "radarr" && resource == "movie":
		switch action {
		case "search":
			command, idsKey = "MoviesSearch", "movieIds"
		case "refresh":
			command, idsKey = "RefreshMovie", "movieIds"
		case "scan":
			command, idsKey = "RescanMovie", "movieIds"
		}
	case service == "sonarr" && resource == "series":
		switch action {
		case "search":
			command, idsKey = "SeriesSearch", "seriesIds"
		case "refresh":
			command, idsKey = "RefreshSeries", "seriesIds"
		case "scan":
			command, idsKey = "RescanSeries", "seriesIds"
		}
	}
	if command == "" {
		return errors.New("supported triggers: Radarr movie or Sonarr series search, refresh, scan; or a listed task")
	}
	return postArrCommand(ctx, client, command, map[string]any{idsKey: []int{id}})
}

func postArrCommand(ctx context.Context, client arrRequester, name string, args map[string]any) error {
	payload := map[string]any{"name": name}
	for key, value := range args {
		payload[key] = value
	}
	var result any
	if err := client.RequestJSON(ctx, "POST", "/command", payload, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("ID must be a positive integer")
	}
	return id, nil
}

func optionValue(args []string, name string) (string, error) {
	for i, arg := range args {
		if strings.HasPrefix(arg, name+"=") {
			return strings.TrimPrefix(arg, name+"="), nil
		}
		if arg == name && i+1 < len(args) {
			return args[i+1], nil
		}
	}
	return "", fmt.Errorf("%s is required", name)
}

func boolOption(args []string, name string) (bool, bool, error) {
	for i, arg := range args {
		if strings.HasPrefix(arg, name+"=") {
			value, err := strconv.ParseBool(strings.TrimPrefix(arg, name+"="))
			return value, err == nil, err
		}
		if arg == name && i+1 < len(args) {
			value, err := strconv.ParseBool(args[i+1])
			return value, err == nil, err
		}
	}
	return false, false, nil
}

func readJSONObject(file string) (map[string]any, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("could not read JSON file: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("invalid JSON object: %w", err)
	}
	if result == nil {
		return nil, errors.New("JSON file must contain an object")
	}
	return result, nil
}

func filesPrompt(deleteFiles bool) string {
	if deleteFiles {
		return " and delete files from disk"
	}
	return " while keeping files on disk"
}
