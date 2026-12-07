package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/aarontully/arrk/internal/connection"
	"golang.org/x/term"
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
	if method == "listgroups" {
		return printNZBGetQueueFromClient(client)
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

func listNZBGetQueue() error {
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	return printNZBGetQueueFromClient(client)
}

func printNZBGetQueueFromClient(client *connection.NZBGetClient) error {
	groups, err := fetchNZBGetQueue(context.Background(), client)
	if err != nil {
		return err
	}
	return printNZBGetQueue(groups)
}

func fetchNZBGetQueue(ctx context.Context, client *connection.NZBGetClient) ([]map[string]any, error) {
	var groups []map[string]any
	if err := client.Call(ctx, "listgroups", []any{}, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

func watchNZBGetQueue() error {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("arrk nzbget watch needs an interactive terminal")
	}
	client, err := loadNZBGetClient()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	fmt.Print("\x1b[?25l")
	defer fmt.Print("\x1b[?25h\n")
	for {
		fmt.Print("\x1b[2J\x1b[H")
		fmt.Printf("NZBGet live queue  •  Updated %s  •  Refreshes every 2 seconds  •  Ctrl+C to exit\n\n", time.Now().Format("15:04:05"))
		groups, err := fetchNZBGetQueue(ctx, client)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			fmt.Printf("Could not refresh queue: %v\n", err)
		} else if err := printNZBGetQueue(groups); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func printNZBGetQueue(groups []map[string]any) error {
	if len(groups) == 0 {
		fmt.Println("NZBGet queue is empty.")
		return nil
	}
	totalBytes, downloadedBytes := uint64(0), uint64(0)
	for _, group := range groups {
		size := nzbGetGroupBytes(group, "FileSize")
		remaining := nzbGetGroupBytes(group, "RemainingSize")
		downloaded := uint64(0)
		if size > remaining {
			downloaded = size - remaining
		}
		totalBytes += size
		downloadedBytes += downloaded
	}
	if totalBytes > 0 {
		fmt.Printf("NZBGet queue: %d item(s), %.1f%% overall (%s of %s)\n", len(groups), float64(downloadedBytes)*100/float64(totalBytes), formatNZBGetBytes(downloadedBytes), formatNZBGetBytes(totalBytes))
	} else {
		fmt.Printf("NZBGet queue: %d item(s)\n", len(groups))
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATUS\tPROGRESS\tDOWNLOADED")
	for _, group := range groups {
		name := nzbGetString(group["NZBName"], group["NZBFilename"])
		if name == "" {
			name = fmt.Sprintf("Download %v", group["NZBID"])
		}
		status := nzbGetString(group["Status"])
		size := nzbGetGroupBytes(group, "FileSize")
		remaining := nzbGetGroupBytes(group, "RemainingSize")
		progress, downloadedDisplay := "—", "—"
		if size > 0 {
			downloaded := uint64(0)
			if size > remaining {
				downloaded = size - remaining
			}
			progress = fmt.Sprintf("%.1f%% %s", float64(downloaded)*100/float64(size), nzbGetProgressBar(downloaded, size, 16))
			downloadedDisplay = fmt.Sprintf("%s / %s", formatNZBGetBytes(downloaded), formatNZBGetBytes(size))
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, status, progress, downloadedDisplay)
	}
	return w.Flush()
}

func nzbGetProgressBar(downloaded, total uint64, width int) string {
	filled := 0
	if total > 0 {
		filled = int(float64(downloaded) / float64(total) * float64(width))
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func nzbGetGroupBytes(group map[string]any, field string) uint64 {
	hi, hasHi := group[field+"Hi"]
	lo, hasLo := group[field+"Lo"]
	if hasHi && hasLo {
		return uint64(uint32(nzbGetNumber(hi)))<<32 | uint64(uint32(nzbGetNumber(lo)))
	}
	megabytes := nzbGetNumber(group[field+"MB"])
	if megabytes <= 0 {
		return 0
	}
	return uint64(megabytes * 1024 * 1024)
}

func nzbGetString(values ...any) string {
	for _, value := range values {
		if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

func nzbGetNumber(value any) float64 {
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

func formatNZBGetBytes(size uint64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	value := float64(size)
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	for _, label := range units {
		value /= unit
		if value < unit || label == "TiB" {
			return fmt.Sprintf("%.1f %s", value, label)
		}
	}
	return fmt.Sprintf("%.1f TiB", value)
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
