package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/aarontully/arrk/internal/connection"
	"golang.org/x/term"
)

func configureResource(args []string) error {
	if len(args) != 3 || args[0] != "sonarr" || args[1] != "root-folder" {
		return errors.New("usage: arrk sonarr configure root-folder PATH")
	}
	client, err := sonarrClientForWrite()
	if err != nil {
		return err
	}
	root, err := client.AddRootFolder(context.Background(), args[2])
	if err != nil {
		return fmt.Errorf("could not configure Sonarr root folder: %w", err)
	}
	fmt.Printf("Sonarr root folder configured: %s (id %d).\n", root.Path, root.ID)
	return nil
}

func updateResource(args []string) error {
	if len(args) < 3 || args[0] != "sonarr" || args[1] != "series" {
		return errors.New("usage: arrk sonarr update series ID --monitored=true|false")
	}
	id, err := strconv.Atoi(args[2])
	if err != nil || id <= 0 {
		return errors.New("Sonarr series ID must be a positive integer")
	}
	var monitored *bool
	for _, arg := range args[3:] {
		key, value, ok := strings.Cut(arg, "=")
		if !ok || key != "--monitored" {
			return errors.New("supported series update: --monitored=true|false")
		}
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return errors.New("--monitored must be true or false")
		}
		monitored = &parsed
	}
	if monitored == nil {
		return errors.New("set --monitored=true or --monitored=false")
	}
	client, err := sonarrClientForWrite()
	if err != nil {
		return err
	}
	series, err := client.SeriesByID(context.Background(), id)
	if err != nil {
		return fmt.Errorf("could not read Sonarr series %d: %w", id, err)
	}
	if err := client.UpdateSeriesMonitored(context.Background(), id, *monitored); err != nil {
		return fmt.Errorf("could not update Sonarr series: %w", err)
	}
	fmt.Printf("Updated %s: monitored=%t.\n", series.Title, *monitored)
	return nil
}

func deleteResource(args []string) error {
	if len(args) < 3 || args[0] != "sonarr" {
		return errors.New("usage: arrk sonarr delete {series|root-folder|indexer|download-client} ID [--delete-files] [--yes]")
	}
	resource := args[1]
	switch resource {
	case "root-folders":
		resource = "root-folder"
	case "download-clients":
		resource = "download-client"
	}
	if resource == "download-client" || resource == "root-folder" || resource == "series" || resource == "indexer" {
		// valid resource
	} else {
		return errors.New("choose series, root-folder, indexer, or download-client")
	}
	id, err := strconv.Atoi(args[2])
	if err != nil || id <= 0 {
		return errors.New("Sonarr resource ID must be a positive integer")
	}
	deleteFiles, yes := false, false
	for _, arg := range args[3:] {
		switch arg {
		case "--delete-files":
			deleteFiles = true
		case "--yes", "-y":
			yes = true
		default:
			return fmt.Errorf("unknown delete option %q", arg)
		}
	}
	if resource != "series" && deleteFiles {
		return errors.New("--delete-files only applies to series")
	}
	client, err := sonarrClientForWrite()
	if err != nil {
		return err
	}
	message := fmt.Sprintf("Remove Sonarr %s %d from its configuration?", resource, id)
	if resource == "series" {
		series, err := client.SeriesByID(context.Background(), id)
		if err != nil {
			return fmt.Errorf("could not read Sonarr series %d: %w", id, err)
		}
		if deleteFiles {
			message = fmt.Sprintf("Remove %s from Sonarr and delete its files from disk?", series.Title)
		} else {
			message = fmt.Sprintf("Remove %s from Sonarr and keep its files on disk?", series.Title)
		}
	} else {
		name, err := sonarrResourceName(context.Background(), client, resource, id)
		if err != nil {
			return err
		}
		message = fmt.Sprintf("Remove Sonarr %s %q (id %d) from its configuration?", resource, name, id)
	}
	if err := confirmAction(message, yes); err != nil {
		return err
	}
	if resource == "series" {
		err = client.DeleteSeries(context.Background(), id, deleteFiles)
	} else {
		err = client.DeleteConfigResource(context.Background(), resource, id)
	}
	if err != nil {
		return fmt.Errorf("could not delete Sonarr %s %d: %w", resource, id, err)
	}
	fmt.Printf("Deleted Sonarr %s %d.\n", resource, id)
	return nil
}

func sonarrResourceName(ctx context.Context, client *connection.SonarrClient, resource string, id int) (string, error) {
	switch resource {
	case "root-folder":
		items, err := client.RootFolders(ctx)
		if err != nil {
			return "", err
		}
		for _, item := range items {
			if item.ID == id {
				return item.Path, nil
			}
		}
	case "indexer":
		items, err := client.Indexers(ctx)
		if err != nil {
			return "", err
		}
		for _, item := range items {
			if item.ID == id {
				return item.Name, nil
			}
		}
	case "download-client":
		items, err := client.DownloadClients(ctx)
		if err != nil {
			return "", err
		}
		for _, item := range items {
			if item.ID == id {
				return item.Name, nil
			}
		}
	}
	return "", fmt.Errorf("no Sonarr %s found with id %d", resource, id)
}

func sonarrClientForWrite() (*connection.SonarrClient, error) {
	config, err := serviceConfig("sonarr")
	if err != nil {
		return nil, err
	}
	return connection.NewSonarrClient(config.URL, config.APIKey)
}

func confirmAction(message string, yes bool) error {
	if yes {
		return nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("this action requires confirmation; rerun with --yes")
	}
	fmt.Printf("%s [y/N] ", message)
	answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return fmt.Errorf("could not read confirmation: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(answer), "y") && !strings.EqualFold(strings.TrimSpace(answer), "yes") {
		return errors.New("cancelled")
	}
	return nil
}
