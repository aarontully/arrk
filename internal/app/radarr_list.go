package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func listRadarrResource(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: arrk radarr list {movies|downloads|collections|blocklist|indexers|root-folders|download-clients|tags|logs|tasks|events|updates|settings}")
	}
	resource := strings.ToLower(args[0])
	client, err := loadArrRequester("radarr")
	if err != nil {
		return err
	}
	ctx := context.Background()
	paths := map[string]string{
		"movies": "/movie", "library": "/movie", "collections": "/collection",
		"indexers": "/indexer", "root-folders": "/rootfolder", "download-clients": "/downloadclient",
		"indexer-schemas": "/indexer/schema", "download-client-schemas": "/downloadclient/schema",
		"tags": "/tag", "logs": "/log?page=1&pageSize=100", "tasks": "/system/task",
		"events": "/history?page=1&pageSize=100", "history": "/history?page=1&pageSize=100", "updates": "/update",
	}
	if resource == "downloads" {
		resource = "queue"
	}
	if resource == "movies" || resource == "library" {
		return listRadarrMovies(ctx, client)
	}
	if resource == "collections" {
		return listRadarrCollections(ctx, client)
	}
	if resource == "queue" {
		return listArrQueue(ctx, client, "/queue?page=1&pageSize=100")
	}
	if resource == "blocklist" {
		return listArrBlocklist(ctx, client, "/blocklist?page=1&pageSize=25")
	}
	if resource == "settings" {
		var result any
		if err := getArrResource(ctx, client, "/config/host", &result); err != nil {
			return err
		}
		return printSanitizedJSON(result)
	}
	path, ok := paths[resource]
	if !ok {
		return errors.New("unknown Radarr list resource")
	}
	return listRadarrJSON(ctx, client, path)
}

func listRadarrMovies(ctx context.Context, client arrRequester) error {
	var items []map[string]any
	if err := getArrResource(ctx, client, "/movie", &items); err != nil {
		return err
	}
	fmt.Printf("Movies: %d\n", len(items))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tYEAR\tMONITORED\tFILE\tPATH")
	for _, item := range items {
		fmt.Fprintf(w, "%v\t%s\t%v\t%v\t%v\t%s\n", item["id"], item["title"], item["year"], item["monitored"], item["hasFile"], item["path"])
	}
	return w.Flush()
}

func listRadarrCollections(ctx context.Context, client arrRequester) error {
	var items []map[string]any
	if err := getArrResource(ctx, client, "/collection", &items); err != nil {
		return err
	}
	fmt.Printf("Collections: %d\n", len(items))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tMONITORED\tMOVIES\tMISSING\tROOT FOLDER")
	for _, item := range items {
		movies, _ := item["movies"].([]any)
		fmt.Fprintf(w, "%v\t%s\t%v\t%d\t%v\t%s\n", item["id"], item["title"], item["monitored"], len(movies), item["missingMovies"], item["rootFolderPath"])
	}
	return w.Flush()
}

func listArrQueue(ctx context.Context, client arrRequester, path string) error {
	var result map[string]any
	if err := getArrResource(ctx, client, path, &result); err != nil {
		return err
	}
	records, _ := result["records"].([]any)
	fmt.Printf("Queue: showing %d of %v item(s)\n", len(records), result["totalRecords"])
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\tTITLE\tLEFT / SIZE\tDETAIL")
	for _, raw := range records {
		item, _ := raw.(map[string]any)
		detail := item["errorMessage"]
		if detail == nil || detail == "" {
			detail = item["statusMessages"]
		}
		fmt.Fprintf(w, "%v\t%v\t%v\t%v / %v\t%v\n", item["id"], item["status"], item["title"], item["sizeleft"], item["size"], detail)
	}
	return w.Flush()
}

func listArrBlocklist(ctx context.Context, client arrRequester, path string) error {
	var result map[string]any
	if err := getArrResource(ctx, client, path, &result); err != nil {
		return err
	}
	records, _ := result["records"].([]any)
	total := result["totalRecords"]
	if total == nil {
		total = len(records)
	}
	fmt.Printf("Blocklist: showing %d of %v item(s)\n", len(records), total)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDATE\tINDEXER\tRELEASE\tMESSAGE")
	for _, raw := range records {
		item, _ := raw.(map[string]any)
		fmt.Fprintf(w, "%v\t%v\t%v\t%v\t%v\n", item["id"], item["date"], item["indexer"], item["sourceTitle"], item["message"])
	}
	return w.Flush()
}

func listRadarrJSON(ctx context.Context, client arrRequester, path string) error {
	var result any
	if err := getArrResource(ctx, client, path, &result); err != nil {
		return err
	}
	if object, ok := result.(map[string]any); ok {
		if records, exists := object["records"]; exists {
			result = map[string]any{"totalRecords": object["totalRecords"], "records": records}
		}
	}
	return printSanitizedJSON(result)
}
