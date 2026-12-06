package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

func listSeerrRequests(args []string) error {
	if len(args) == 0 {
		client, err := loadArrRequester("seerr")
		if err != nil {
			return err
		}
		var result any
		if err := getArrResource(context.Background(), client, "/request?take=100&skip=0", &result); err != nil {
			return err
		}
		return printSanitizedJSON(result)
	}
	var filter, mediaType, user, title, contains, from, to string
	var compact, titlesOnly bool
	flags := flag.NewFlagSet("list seerr requests", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&filter, "filter", "", "request availability/status filter")
	flags.StringVar(&mediaType, "type", "", "movie or tv")
	flags.StringVar(&user, "user", "", "match requester display name or username")
	flags.StringVar(&title, "title", "", "match an exact media title")
	flags.StringVar(&contains, "contains", "", "match text in a media title")
	flags.StringVar(&from, "from", "", "include requests created on or after YYYY-MM-DD")
	flags.StringVar(&to, "to", "", "include requests created on or before YYYY-MM-DD")
	flags.BoolVar(&compact, "compact", false, "show a concise table")
	flags.BoolVar(&titlesOnly, "titles-only", false, "print matching titles only")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return errors.New("usage: arrk seerr list requests [--filter FILTER] [--type movie|tv] [--user NAME] [--title TITLE | --contains TEXT] [--from YYYY-MM-DD] [--to YYYY-MM-DD] [--compact | --titles-only]")
	}
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter != "" && !oneOfSeerr(filter, "all", "pending", "approved", "unavailable", "available", "processing", "failed", "completed", "deleted", "not-completed") {
		return errors.New("--filter must be all, pending, approved, unavailable, available, processing, failed, completed, deleted, or not-completed")
	}
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType != "" && mediaType != "movie" && mediaType != "tv" {
		return errors.New("--type must be movie or tv")
	}
	if title != "" && contains != "" {
		return errors.New("use either --title or --contains, not both")
	}
	if compact && titlesOnly {
		return errors.New("use either --compact or --titles-only, not both")
	}
	fromDate, err := parseRequestDate("--from", from)
	if err != nil {
		return err
	}
	toDate, err := parseRequestDate("--to", to)
	if err != nil {
		return err
	}
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return errors.New("--from must be on or before --to")
	}

	client, err := loadArrRequester("seerr")
	if err != nil {
		return err
	}
	requests, err := fetchSeerrRequests(client, filter, mediaType)
	if err != nil {
		return err
	}
	needsTitles := compact || titlesOnly || title != "" || contains != ""
	titles := make(map[string]string)
	filtered := make([]map[string]any, 0, len(requests))
	for _, request := range requests {
		if filter == "not-completed" && isSeerrCompleted(request["status"]) {
			continue
		}
		if user != "" && !strings.Contains(strings.ToLower(seerrRequester(request)), strings.ToLower(user)) {
			continue
		}
		created, hasCreated := requestDate(request)
		if fromDate != nil && (!hasCreated || created.Before(*fromDate)) {
			continue
		}
		if toDate != nil && (!hasCreated || created.After(toDate.Add(24*time.Hour-time.Nanosecond))) {
			continue
		}
		if needsTitles {
			name, err := seerrRequestTitle(client, request, titles)
			if err != nil {
				return err
			}
			if title != "" && !strings.EqualFold(name, strings.TrimSpace(title)) {
				continue
			}
			if contains != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(strings.TrimSpace(contains))) {
				continue
			}
			request["title"] = name
		}
		filtered = append(filtered, request)
	}

	if titlesOnly {
		for _, request := range filtered {
			fmt.Println(request["title"])
		}
		return nil
	}
	if compact {
		return printSeerrRequestsTable(filtered)
	}
	return printSanitizedJSON(map[string]any{
		"pageInfo": map[string]any{"results": len(filtered)},
		"results":  filtered,
	})
}

func oneOfSeerr(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}

func fetchSeerrRequests(client arrRequester, filter, mediaType string) ([]map[string]any, error) {
	const pageSize = 100
	requests := make([]map[string]any, 0)
	for skip := 0; ; skip += pageSize {
		query := url.Values{}
		query.Set("take", strconv.Itoa(pageSize))
		query.Set("skip", strconv.Itoa(skip))
		if filter != "" && filter != "all" && filter != "not-completed" {
			query.Set("filter", filter)
		}
		if mediaType != "" {
			query.Set("mediaType", mediaType)
		}
		var response map[string]any
		if err := getArrResource(context.Background(), client, "/request?"+query.Encode(), &response); err != nil {
			return nil, err
		}
		page, _ := response["results"].([]any)
		for _, item := range page {
			if request, ok := item.(map[string]any); ok {
				requests = append(requests, request)
			}
		}
		pageInfo, _ := response["pageInfo"].(map[string]any)
		pages := int(numberValue(pageInfo["pages"]))
		if len(page) == 0 || (pages > 0 && (skip/pageSize)+1 >= pages) || (pages == 0 && len(page) < pageSize) {
			break
		}
	}
	return requests, nil
}

func isSeerrCompleted(value any) bool {
	return int(numberValue(value)) == 5 || strings.EqualFold(strings.TrimSpace(fmt.Sprint(value)), "completed")
}

func seerrRequestTitle(client arrRequester, request map[string]any, cache map[string]string) (string, error) {
	media, _ := request["media"].(map[string]any)
	typeName := strings.ToLower(firstString(request["type"], request["mediaType"], media["mediaType"]))
	if typeName == "tv" || typeName == "series" {
		typeName = "tv"
	} else {
		typeName = "movie"
	}
	mediaID := numberValue(media["tmdbId"])
	if mediaID == 0 {
		mediaID = numberValue(request["mediaId"])
	}
	cacheKey := typeName + "/" + strconv.FormatInt(int64(mediaID), 10)
	if name, ok := cache[cacheKey]; ok {
		return name, nil
	}
	if name := firstString(request["title"], media["title"], media["name"]); name != "" {
		cache[cacheKey] = name
		return name, nil
	}
	if mediaID == 0 {
		return fmt.Sprintf("[%s request %v]", typeName, request["id"]), nil
	}
	var details map[string]any
	if err := getArrResource(context.Background(), client, fmt.Sprintf("/%s/%d", typeName, int64(mediaID)), &details); err != nil {
		return "", err
	}
	name := findSeerrTitle(details)
	if name == "" {
		name = fmt.Sprintf("[%s %d]", typeName, int64(mediaID))
	}
	cache[cacheKey] = name
	return name, nil
}

func findSeerrTitle(value any) string {
	switch v := value.(type) {
	case map[string]any:
		if name := firstString(v["title"], v["name"]); name != "" {
			return name
		}
		for _, key := range []string{"mediaInfo", "results", "media"} {
			if name := findSeerrTitle(v[key]); name != "" {
				return name
			}
		}
	case []any:
		for _, item := range v {
			if name := findSeerrTitle(item); name != "" {
				return name
			}
		}
	}
	return ""
}

func printSeerrRequestsTable(requests []map[string]any) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tTYPE\tREQUEST\tMEDIA\tREQUESTED BY\tDATE")
	for _, request := range requests {
		media, _ := request["media"].(map[string]any)
		is4k, _ := request["is4k"].(bool)
		mediaStatusKey := "status"
		if is4k {
			mediaStatusKey = "status4k"
		}
		title := firstString(request["title"], media["title"], media["name"])
		if title == "" {
			title = fmt.Sprintf("[%s %d]", firstString(request["type"], media["mediaType"]), int64(numberValue(media["tmdbId"])))
		}
		typeName := firstString(request["type"], request["mediaType"], media["mediaType"])
		requested, hasDate := requestDate(request)
		date := ""
		if hasDate {
			date = requested.Format("2006-01-02")
		}
		fmt.Fprintf(w, "%v\t%s\t%s\t%s\t%s\t%s\t%s\n",
			request["id"], title, typeName, requestStatusName(request["status"]), mediaStatusName(media[mediaStatusKey]), seerrRequester(request), date)
	}
	return w.Flush()
}

func requestStatusName(value any) string {
	switch int(numberValue(value)) {
	case 1:
		return "pending"
	case 2:
		return "approved"
	case 3:
		return "declined"
	case 4:
		return "failed"
	case 5:
		return "completed"
	default:
		return fmt.Sprint(value)
	}
}

func mediaStatusName(value any) string {
	switch int(numberValue(value)) {
	case 1:
		return "unknown"
	case 2:
		return "pending"
	case 3:
		return "processing"
	case 4:
		return "partial"
	case 5:
		return "available"
	case 6:
		return "deleted"
	default:
		return fmt.Sprint(value)
	}
}

func seerrRequester(request map[string]any) string {
	user, _ := request["requestedBy"].(map[string]any)
	return firstString(user["displayName"], user["username"], user["plexUsername"], user["email"])
}

func requestDate(request map[string]any) (time.Time, bool) {
	value := firstString(request["createdAt"])
	if value == "" {
		return time.Time{}, false
	}
	date, err := time.Parse(time.RFC3339, value)
	return date, err == nil
}

func parseRequestDate(flagName, value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, fmt.Errorf("%s must use YYYY-MM-DD", flagName)
	}
	return &date, nil
}

func firstString(values ...any) string {
	for _, value := range values {
		if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

func numberValue(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0
	}
}
