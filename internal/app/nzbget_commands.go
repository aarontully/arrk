package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aarontully/arrk/internal/connection"
)

func loadNZBGetClient() (*connection.NZBGetClient, error) {
	config, err := serviceConfig("nzbget")
	if err != nil {
		return nil, err
	}
	return connection.NewNZBGetClient(config.URL, config.Username, config.Password)
}

func listNZBGetResource(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: arrk nzbget list {queue|history|status|settings|volumes}")
	}
	resource := strings.ToLower(args[0])
	method := map[string]string{"queue": "listgroups", "downloads": "listgroups", "history": "history", "status": "status", "settings": "config", "volumes": "servervolumes"}[resource]
	if method == "" {
		return fmt.Errorf("unknown NZBGet list resource %q", resource)
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	params := []any{}
	if method == "history" {
		params = []any{100}
	}
	var result any
	if err := client.Call(context.Background(), method, params, &result); err != nil {
		return err
	}
	return printSanitizedJSON(result)
}

func showNZBGetResource(args []string) error {
	if len(args) != 3 || strings.ToLower(args[1]) != "download" {
		return errors.New("usage: arrk nzbget show download ID")
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	var groups []map[string]any
	if err := client.Call(context.Background(), "listgroups", []any{}, &groups); err != nil {
		return err
	}
	for _, group := range groups {
		if fmt.Sprint(group["NZBID"]) == fmt.Sprint(id) {
			return printSanitizedJSON(group)
		}
	}
	return fmt.Errorf("NZBGet queue item %d was not found", id)
}

func searchNZBGetResource(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: arrk nzbget search {queue|history} QUERY")
	}
	resource := strings.ToLower(args[0])
	method := map[string]string{"queue": "listgroups", "history": "history"}[resource]
	if method == "" {
		return errors.New("NZBGet search target must be queue or history")
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	params := []any{}
	if method == "history" {
		params = []any{100}
	}
	var items []map[string]any
	if err := client.Call(context.Background(), method, params, &items); err != nil {
		return err
	}
	query := strings.ToLower(strings.TrimSpace(strings.Join(args[1:], " ")))
	if query == "" {
		return errors.New("search query cannot be empty")
	}
	results := make([]map[string]any, 0)
	for _, item := range items {
		if strings.Contains(strings.ToLower(fmt.Sprint(item["NZBName"])), query) {
			results = append(results, item)
		}
	}
	fmt.Printf("%d NZBGet %s match(es) for %q.\n", len(results), resource, query)
	return printSanitizedJSON(results)
}

func deleteNZBGetResource(args []string) error {
	if len(args) < 3 || (strings.ToLower(args[1]) != "download" && strings.ToLower(args[1]) != "queue") {
		return errors.New("usage: arrk nzbget delete download ID [--yes]")
	}
	id, err := parseID(args[2])
	if err != nil {
		return err
	}
	yes := false
	for _, arg := range args[3:] {
		if arg == "--yes" || arg == "-y" {
			yes = true
		} else {
			return fmt.Errorf("unknown delete option %q", arg)
		}
	}
	if err := confirmAction(fmt.Sprintf("Remove NZBGet download %d from the queue and place it in history?", id), yes); err != nil {
		return err
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	var success bool
	if err := client.Call(context.Background(), "editqueue", []any{"GroupDelete", "", []int{id}}, &success); err != nil {
		return err
	}
	if !success {
		return errors.New("NZBGet did not remove the queue item")
	}
	fmt.Printf("Removed NZBGet download %d.\n", id)
	return nil
}

func triggerNZBGetResource(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: arrk nzbget trigger {pause|resume} download")
	}
	action := strings.ToLower(args[0])
	if strings.ToLower(args[1]) != "download" {
		return errors.New("NZBGet trigger target must be download")
	}
	method := map[string]string{"pause": "pausedownload", "resume": "resumedownload"}[action]
	if method == "" {
		return errors.New("NZBGet supports trigger pause download and resume download")
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	var success bool
	if err := client.Call(context.Background(), method, []any{}, &success); err != nil {
		return err
	}
	if !success {
		return fmt.Errorf("NZBGet did not %s downloads", action)
	}
	fmt.Printf("NZBGet downloads %sd.\n", action)
	return nil
}
