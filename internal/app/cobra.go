package app

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var serviceNames = []string{"sonarr", "radarr", "prowlarr", "seerr", "plex", "nzbget"}

func Run(args []string) error {
	root := newRootCommand()
	root.SetArgs(normalizeSetupFlags(args))
	return root.Execute()
}

func normalizeSetupFlags(args []string) []string {
	normalized := append([]string(nil), args...)
	for i, arg := range normalized {
		switch arg {
		case "-url":
			normalized[i] = "--url"
		case "-api":
			normalized[i] = "--api"
		case "-token":
			normalized[i] = "--token"
		case "-username":
			normalized[i] = "--username"
		case "-password":
			normalized[i] = "--password"
		}
	}
	return normalized
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "arrk",
		Short:         "Manage and inspect your media services",
		Version:       Version(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(&cobra.Command{Use: "doctor", Short: "Check every configured service", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, args []string) error { return runDoctor(args) }})
	root.AddCommand(&cobra.Command{Use: "config", Short: "Consolidate service settings into one config file", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, args []string) error { return consolidateConfig(args) }})
	root.AddCommand(&cobra.Command{Use: "version", Short: "Print the arrk version", Args: cobra.NoArgs, Run: func(_ *cobra.Command, _ []string) { fmt.Printf("arrk %s\n", Version()) }})
	root.AddCommand(legacySetupCommand())
	root.AddCommand(legacyCheckCommand())
	root.AddCommand(legacyResourceCommand("list", "List service resources", listResources))
	root.AddCommand(legacyResourceCommand("configure", "Configure a service resource", configureResource))
	root.AddCommand(updateCommand())
	root.AddCommand(legacyResourceCommand("delete", "Delete a service resource", deleteResource))
	for _, name := range serviceNames {
		root.AddCommand(serviceCommand(name))
	}
	return root
}

func updateCommand() *cobra.Command {
	var version string
	cmd := &cobra.Command{
		Use:     "update [SERVICE RESOURCE ID ...]",
		Short:   "Update arrk or a service resource",
		Example: "arrk update\narrk update --version v1.2.3",
		Args:    cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				if version != "" {
					return fmt.Errorf("--version can only be used to update arrk; use `arrk SERVICE update` to update a service resource")
				}
				return updateResource(args)
			}
			return updateArrk(version)
		},
	}
	cmd.Flags().StringVar(&version, "version", "", "install a specific arrk release version")
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func serviceCommand(service string) *cobra.Command {
	cmd := &cobra.Command{Use: service, Short: serviceDisplayName(service) + " commands", Args: cobra.NoArgs}
	if service == "nzbget" {
		cmd.RunE = func(_ *cobra.Command, _ []string) error { return listNZBGetQueue() }
		cmd.AddCommand(&cobra.Command{
			Use:   "watch",
			Short: "Watch NZBGet queue progress live",
			Args:  cobra.NoArgs,
			RunE:  func(_ *cobra.Command, _ []string) error { return watchNZBGetQueue() },
		})
	}
	cmd.AddCommand(setupCommand(service))
	cmd.AddCommand(&cobra.Command{Use: "check", Short: "Check service connectivity and health", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error { return runServiceCheck(service) }})
	cmd.AddCommand(resourceCommand(service, "list", "List resources", func(args []string) error { return listResources(append([]string{service}, args...)) }))
	cmd.AddCommand(resourceCommand(service, "show", "Show resource details", func(args []string) error {
		all := append([]string{service}, args...)
		if service == "prowlarr" || service == "seerr" || service == "plex" {
			return showOtherResource(all)
		}
		return showResource(all)
	}))
	cmd.AddCommand(resourceCommand(service, "search", "Search service resources", func(args []string) error {
		all := append([]string{service}, args...)
		if service == "prowlarr" || service == "seerr" || service == "plex" {
			return searchOtherResource(all)
		}
		return searchResources(all)
	}))
	cmd.AddCommand(resourceCommand(service, "add", "Add a resource", func(args []string) error {
		all := append([]string{service}, args...)
		if service == "seerr" {
			return addSeerrRequest(all)
		}
		return addResource(all)
	}))
	cmd.AddCommand(resourceCommand(service, "configure", "Configure a resource", func(args []string) error { return configureArrResource(append([]string{service}, args...)) }))
	cmd.AddCommand(resourceCommand(service, "update", "Update a resource", func(args []string) error {
		all := append([]string{service}, args...)
		if service == "seerr" {
			return updateSeerrRequest(all)
		}
		return updateArrResource(all)
	}))
	cmd.AddCommand(resourceCommand(service, "delete", "Delete a resource", func(args []string) error {
		all := append([]string{service}, args...)
		if service == "nzbget" {
			return deleteNZBGetResource(all[1:])
		}
		return deleteArrResource(all)
	}))
	cmd.AddCommand(resourceCommand(service, "trigger", "Trigger a service action", func(args []string) error {
		if service == "nzbget" {
			return triggerNZBGetResource(args)
		}
		return triggerResource(append([]string{service}, args...))
	}))
	return cmd
}

func resourceCommand(service, name, short string, run func([]string) error) *cobra.Command {
	cmd := &cobra.Command{Use: name + " [resource] [arguments]", Short: short, Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if containsHelp(args) {
			return cmd.Help()
		}
		return run(args)
	}}
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func setupCommand(service string) *cobra.Command {
	return makeSetupCommand("setup", func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 {
			return fmt.Errorf("setup takes no positional arguments")
		}
		return saveSetup(service, cmd)
	})
}

func legacySetupCommand() *cobra.Command {
	return makeSetupCommand("setup SERVICE", func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 || !supportedService(args[0]) {
			return fmt.Errorf("usage: arrk setup SERVICE (supported: %s)", strings.Join(serviceNames, ", "))
		}
		return saveSetup(strings.ToLower(args[0]), cmd)
	})
}

func makeSetupCommand(use string, run func(*cobra.Command, []string) error) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: "Save service connection settings", Args: cobra.ArbitraryArgs, RunE: run}
	cmd.Flags().String("url", "", "Service URL")
	cmd.Flags().String("api", "", "Service API key")
	cmd.Flags().String("token", "", "Service token")
	cmd.Flags().String("username", "", "Service username")
	cmd.Flags().String("password", "", "Service password")
	return cmd
}

func saveSetup(service string, cmd *cobra.Command) error {
	get := func(names ...string) string {
		for _, name := range names {
			if value, _ := cmd.Flags().GetString(name); value != "" {
				return value
			}
		}
		return ""
	}
	args := []string{service}
	for _, pair := range [][2]string{{"url", get("url")}, {"api", get("api")}, {"token", get("token")}, {"username", get("username")}, {"password", get("password")}} {
		if pair[1] != "" {
			args = append(args, "--"+pair[0], pair[1])
		}
	}
	return setup(args)
}

func legacyCheckCommand() *cobra.Command {
	return &cobra.Command{Use: "check SERVICE", Short: "Check one service", Args: cobra.ExactArgs(1), ValidArgs: serviceNames, RunE: func(_ *cobra.Command, args []string) error { return runCheck(args) }}
}

func legacyResourceCommand(name, short string, run func([]string) error) *cobra.Command {
	cmd := &cobra.Command{Use: name + " [service] [arguments]", Short: short, Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if containsHelp(args) {
			return cmd.Help()
		}
		return run(args)
	}}
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func containsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}
