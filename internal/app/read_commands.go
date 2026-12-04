package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func showResource(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: arrk SERVICE show RESOURCE ID")
	}
	service, resource := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service == "nzbget" {
		return showNZBGetResource(args)
	}
	id, err := strconv.Atoi(args[2])
	if err != nil || id <= 0 {
		return errors.New("resource ID must be a positive integer")
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	ctx := context.Background()
	var result map[string]any
	switch service {
	case "radarr":
		switch resource {
		case "movie":
			if err := getArrResource(ctx, client, fmt.Sprintf("/movie/%d", id), &result); err != nil {
				return err
			}
			var history any
			if err := getArrResource(ctx, client, fmt.Sprintf("/history/movie?movieId=%d&includeMovie=false&page=1&pageSize=100", id), &history); err != nil {
				return err
			}
			var files any
			if err := getArrResource(ctx, client, fmt.Sprintf("/moviefile?movieId=%d", id), &files); err != nil {
				return err
			}
			result["history"] = history
			result["movieFiles"] = files
		case "collection":
			if err := getArrResource(ctx, client, fmt.Sprintf("/collection/%d", id), &result); err != nil {
				return err
			}
		default:
			return errors.New("Radarr show supports movie or collection")
		}
	case "sonarr":
		switch resource {
		case "series":
			if err := getArrResource(ctx, client, fmt.Sprintf("/series/%d", id), &result); err != nil {
				return err
			}
			var episodes, history any
			if err := getArrResource(ctx, client, fmt.Sprintf("/episode?seriesId=%d", id), &episodes); err != nil {
				return err
			}
			if err := getArrResource(ctx, client, fmt.Sprintf("/history/series?seriesId=%d&includeSeries=false&page=1&pageSize=100", id), &history); err != nil {
				return err
			}
			result["episodes"] = episodes
			result["history"] = history
		case "episode":
			if err := getArrResource(ctx, client, fmt.Sprintf("/episode/%d", id), &result); err != nil {
				return err
			}
		default:
			return errors.New("Sonarr show supports series or episode")
		}
	default:
		return fmt.Errorf("show commands are not available for %s yet", serviceDisplayName(service))
	}
	return printSanitizedJSON(result)
}

func searchResources(args []string) error {
	if len(args) < 3 {
		return errors.New("usage: arrk SERVICE search {library|collections} QUERY")
	}
	service, target := strings.ToLower(args[0]), strings.ToLower(args[1])
	if service == "nzbget" {
		return searchNZBGetResource(args[1:])
	}
	if target == "releases" {
		if len(args) != 4 {
			return errors.New("usage: arrk radarr search releases movie ID; arrk sonarr search releases episode ID")
		}
		resource := strings.ToLower(args[2])
		id, err := strconv.Atoi(args[3])
		if err != nil || id <= 0 {
			return errors.New("ID must be a positive integer")
		}
		var path string
		switch {
		case service == "radarr" && resource == "movie":
			path = fmt.Sprintf("/release?movieId=%d", id)
		case service == "sonarr" && resource == "episode":
			path = fmt.Sprintf("/release?episodeId=%d", id)
		default:
			return errors.New("manual release search uses a Radarr movie ID or Sonarr episode ID")
		}
		client, err := loadArrRequester(service)
		if err != nil {
			return err
		}
		var releases any
		if err := getArrResource(context.Background(), client, path, &releases); err != nil {
			return err
		}
		return printSanitizedJSON(releases)
	}
	query := strings.TrimSpace(strings.Join(args[2:], " "))
	if query == "" {
		return errors.New("search query cannot be empty")
	}
	path := ""
	switch service {
	case "radarr":
		switch target {
		case "library", "movies":
			path = "/movie"
		case "collections":
			path = "/collection"
		default:
			return errors.New("Radarr search target must be library or collections")
		}
	case "sonarr":
		if target != "library" && target != "series" {
			return errors.New("Sonarr search target must be library")
		}
		path = "/series"
	default:
		return fmt.Errorf("search commands are not available for %s yet", serviceDisplayName(service))
	}
	client, err := loadArrRequester(service)
	if err != nil {
		return err
	}
	var items []map[string]any
	if err := getArrResource(context.Background(), client, path, &items); err != nil {
		return err
	}
	needle := strings.ToLower(query)
	results := make([]map[string]any, 0)
	for _, item := range items {
		title := strings.ToLower(fmt.Sprint(item["title"]))
		if strings.Contains(title, needle) {
			results = append(results, item)
		}
	}
	fmt.Printf("%d match(es) for %q.\n", len(results), query)
	return printSanitizedJSON(results)
}
