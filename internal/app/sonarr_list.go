package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/aarontully/arrk/internal/connection"
)

func listResources(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: arrk SERVICE list RESOURCE")
	}
	service := strings.ToLower(args[0])
	if service == "radarr" {
		return listRadarrResource(args[1:])
	}
	if service == "prowlarr" || service == "seerr" || service == "plex" {
		return listOtherResource(service, args[1:])
	}
	if service == "nzbget" {
		return listNZBGetResource(args[1:])
	}
	if service != "sonarr" {
		return fmt.Errorf("list commands are not available for %s yet", serviceDisplayName(service))
	}
	if len(args) < 2 {
		return errors.New("usage: arrk sonarr list RESOURCE")
	}
	resource := args[1]
	var exactName, nameContains string
	filterArgs := args[2:]
	if resource == "series" {
		flags := flag.NewFlagSet("list sonarr series", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		flags.StringVar(&exactName, "name", "", "exact series name")
		flags.StringVar(&nameContains, "contains", "", "case-insensitive series name substring")
		flags.StringVar(&nameContains, "name-contains", "", "case-insensitive series name substring")
		if err := flags.Parse(filterArgs); err != nil || flags.NArg() != 0 {
			return errors.New("usage: arrk sonarr list series [--name NAME | --contains TEXT]")
		}
		nameSet, containsSet := false, false
		containsAliasSet := false
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "name" {
				nameSet = true
			}
			if f.Name == "contains" {
				containsSet = true
			}
			if f.Name == "name-contains" {
				containsAliasSet = true
			}
		})
		if containsSet && containsAliasSet {
			return errors.New("use only one of --contains and --name-contains")
		}
		containsSet = containsSet || containsAliasSet
		if nameSet && containsSet {
			return errors.New("use either --name or --contains, not both")
		}
		if nameSet && strings.TrimSpace(exactName) == "" {
			return errors.New("--name cannot be empty")
		}
		if containsSet && strings.TrimSpace(nameContains) == "" {
			return errors.New("--contains cannot be empty")
		}
		exactName = strings.TrimSpace(exactName)
		nameContains = strings.TrimSpace(nameContains)
	} else if len(filterArgs) != 0 {
		return errors.New("name filters are only supported for Sonarr series")
	}
	config, err := serviceConfig("sonarr")
	if err != nil {
		return err
	}
	client, err := connection.NewSonarrClient(config.URL, config.APIKey)
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch resource {
	case "series":
		items, err := client.Series(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr series: %w", err)
		}
		filtered := make([]connection.SonarrSeries, 0, len(items))
		for _, item := range items {
			if exactName != "" && !strings.EqualFold(item.Title, exactName) {
				continue
			}
			if nameContains != "" && !strings.Contains(strings.ToLower(item.Title), strings.ToLower(nameContains)) {
				continue
			}
			filtered = append(filtered, item)
		}
		if exactName != "" || nameContains != "" {
			fmt.Printf("Series: %d matched from %d\n", len(filtered), len(items))
		} else {
			fmt.Printf("Series: %d\n", len(filtered))
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tTITLE\tYEAR\tMONITORED\tEPISODES\tSTATUS\tPATH")
		for _, item := range filtered {
			fmt.Fprintf(w, "%d\t%s\t%d\t%t\t%d/%d\t%s\t%s\n", item.ID, item.Title, item.Year, item.Monitored, item.Statistics.EpisodeFileCount, item.Statistics.EpisodeCount, item.Status, item.Path)
		}
		return w.Flush()
	case "root-folders", "rootfolders":
		items, err := client.RootFolders(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr root folders: %w", err)
		}
		fmt.Printf("Root folders: %d\n", len(items))
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tACCESSIBLE\tFREE SPACE\tPATH")
		for _, item := range items {
			fmt.Fprintf(w, "%d\t%t\t%s\t%s\n", item.ID, item.Accessible, formatBytes(item.FreeSpace), item.Path)
		}
		return w.Flush()
	case "queue":
		result, err := client.Queue(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr queue: %w", err)
		}
		fmt.Printf("Queue: showing %d of %d item(s)\n", len(result.Records), result.TotalRecords)
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tTITLE\tLEFT / SIZE\tDETAIL")
		for _, item := range result.Records {
			detail := item.ErrorMessage
			if detail == "" {
				detail = item.EstimatedCompletionTime
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%s / %s\t%s\n", item.ID, item.Status, item.Title, formatBytes(item.SizeLeft), formatBytes(item.Size), detail)
		}
		return w.Flush()
	case "downloads":
		result, err := client.Queue(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr downloads: %w", err)
		}
		fmt.Printf("Downloads: showing %d of %d item(s)\n", len(result.Records), result.TotalRecords)
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tTITLE\tLEFT / SIZE\tDETAIL")
		for _, item := range result.Records {
			detail := item.ErrorMessage
			if detail == "" {
				detail = item.EstimatedCompletionTime
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%s / %s\t%s\n", item.ID, item.Status, item.Title, formatBytes(item.SizeLeft), formatBytes(item.Size), detail)
		}
		return w.Flush()
	case "indexers":
		items, err := client.Indexers(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr indexers: %w", err)
		}
		fmt.Printf("Indexers: %d\n", len(items))
		return printProviderList(items)
	case "download-clients", "downloadclients":
		items, err := client.DownloadClients(ctx)
		if err != nil {
			return fmt.Errorf("could not list Sonarr download clients: %w", err)
		}
		fmt.Printf("Download clients: %d\n", len(items))
		return printProviderList(items)
	case "blocklist", "logs", "tasks", "events", "history", "updates":
		if resource == "blocklist" {
			return listArrBlocklist(ctx, client, "/blocklist?page=1&pageSize=25")
		}
		paths := map[string]string{"blocklist": "/blocklist?page=1&pageSize=100", "logs": "/log?page=1&pageSize=100", "tasks": "/system/task", "events": "/history?page=1&pageSize=100", "history": "/history?page=1&pageSize=100", "updates": "/update"}
		var result any
		if err := client.RequestJSON(ctx, "GET", paths[resource], nil, &result); err != nil {
			return fmt.Errorf("could not list Sonarr %s: %w", resource, err)
		}
		return printSanitizedJSON(result)
	case "indexer-schemas", "download-client-schemas":
		path := "/indexer/schema"
		if resource == "download-client-schemas" {
			path = "/downloadclient/schema"
		}
		var result any
		if err := client.RequestJSON(ctx, "GET", path, nil, &result); err != nil {
			return fmt.Errorf("could not list Sonarr %s: %w", resource, err)
		}
		return printSanitizedJSON(result)
	case "settings":
		var result map[string]any
		if err := client.RequestJSON(ctx, "GET", "/config/host", nil, &result); err != nil {
			return err
		}
		return printSanitizedJSON(result)
	default:
		return errors.New("unknown Sonarr resource; choose series, root-folders, queue, indexers, or download-clients")
	}
}

func printProviderList(items []connection.SonarrProvider) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tENABLED\tNAME\tTYPE\tPROTOCOL")
	for _, item := range items {
		fmt.Fprintf(w, "%d\t%t\t%s\t%s\t%s\n", item.ID, item.Enable, item.Name, item.Implementation, item.Protocol)
	}
	return w.Flush()
}

func formatBytes(value int64) string {
	if value < 0 {
		return "unknown"
	}
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	size := float64(value)
	unit := 0
	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d B", value)
	}
	return fmt.Sprintf("%.1f %s", size, units[unit])
}
