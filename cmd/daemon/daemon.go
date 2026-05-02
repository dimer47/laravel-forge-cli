package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// DaemonOptions holds the dependencies injected into daemon commands.
type DaemonOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdDaemon returns the parent "daemon" command with all subcommands.
func NewCmdDaemon(opts *DaemonOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Manage Laravel Forge background processes (daemons)",
		Long:  "List, inspect, create, update, delete, restart daemons and view their logs.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newLogCmd(opts))
	cmd.AddCommand(newRestartCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *DaemonOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all background processes on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "command", "user", "status", "processes", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *DaemonOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get details of a background process",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			daemonID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%s", org, serverID, daemonID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, data, nil)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// create
// --------------------------------------------------------------------------

func newCreateCmd(opts *DaemonOptions) *cobra.Command {
	var (
		name         string
		command      string
		user         string
		siteID       int
		directory    string
		processes    int
		startsecs    int
		stopwaitsecs int
		stopsignal   string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new background process",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes", org, serverID)

			payload := map[string]interface{}{
				"name":         name,
				"command":      command,
				"user":         user,
				"processes":    processes,
				"startsecs":    startsecs,
				"stopwaitsecs": stopwaitsecs,
			}
			if siteID != 0 {
				payload["site_id"] = siteID
			}
			if directory != "" {
				payload["directory"] = directory
			}
			if stopsignal != "" {
				payload["stopsignal"] = stopsignal
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Post(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Daemon name")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&command, "command", "", "Command to run")
	_ = cmd.MarkFlagRequired("command")
	cmd.Flags().StringVar(&user, "user", "forge", "User to run the process as (root or forge)")
	cmd.Flags().IntVar(&siteID, "site-id", 0, "Associated site ID")
	cmd.Flags().StringVar(&directory, "directory", "", "Working directory")
	cmd.Flags().IntVar(&processes, "processes", 1, "Number of processes")
	cmd.Flags().IntVar(&startsecs, "startsecs", 10, "Seconds the process must stay running to be considered started")
	cmd.Flags().IntVar(&stopwaitsecs, "stopwaitsecs", 10, "Seconds to wait for the process to stop")
	cmd.Flags().StringVar(&stopsignal, "stopsignal", "", "Signal to send when stopping the process")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *DaemonOptions) *cobra.Command {
	var (
		name         string
		command      string
		user         string
		siteID       int
		directory    string
		processes    int
		startsecs    int
		stopwaitsecs int
		stopsignal   string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a background process",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			daemonID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%s", org, serverID, daemonID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
			}
			if cmd.Flags().Changed("command") {
				payload["command"] = command
			}
			if cmd.Flags().Changed("user") {
				payload["user"] = user
			}
			if cmd.Flags().Changed("site-id") {
				payload["site_id"] = siteID
			}
			if cmd.Flags().Changed("directory") {
				payload["directory"] = directory
			}
			if cmd.Flags().Changed("processes") {
				payload["processes"] = processes
			}
			if cmd.Flags().Changed("startsecs") {
				payload["startsecs"] = startsecs
			}
			if cmd.Flags().Changed("stopwaitsecs") {
				payload["stopwaitsecs"] = stopwaitsecs
			}
			if cmd.Flags().Changed("stopsignal") {
				payload["stopsignal"] = stopsignal
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Put(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Daemon name")
	cmd.Flags().StringVar(&command, "command", "", "Command to run")
	cmd.Flags().StringVar(&user, "user", "", "User to run the process as (root or forge)")
	cmd.Flags().IntVar(&siteID, "site-id", 0, "Associated site ID")
	cmd.Flags().StringVar(&directory, "directory", "", "Working directory")
	cmd.Flags().IntVar(&processes, "processes", 0, "Number of processes")
	cmd.Flags().IntVar(&startsecs, "startsecs", 0, "Seconds the process must stay running to be considered started")
	cmd.Flags().IntVar(&stopwaitsecs, "stopwaitsecs", 0, "Seconds to wait for the process to stop")
	cmd.Flags().StringVar(&stopsignal, "stopsignal", "", "Signal to send when stopping the process")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *DaemonOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a background process",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			daemonID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete daemon %s? [y/N]: ", daemonID)
				var answer string
				fmt.Scanln(&answer)
				answer = strings.TrimSpace(strings.ToLower(answer))
				if answer != "y" && answer != "yes" {
					fmt.Fprintln(os.Stderr, "Aborted.")
					return nil
				}
			}

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%s", org, serverID, daemonID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Daemon %s deleted successfully.\n", daemonID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// log
// --------------------------------------------------------------------------

func newLogCmd(opts *DaemonOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log <id>",
		Short: "Get the log of a background process",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			daemonID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%s/log", org, serverID, daemonID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, data, nil)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// restart
// --------------------------------------------------------------------------

func newRestartCmd(opts *DaemonOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restart <id>",
		Short: "Restart a background process",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			daemonID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%s/actions", org, serverID, daemonID)

			payload := map[string]string{"action": "restart"}
			_, err = client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Daemon %s restart initiated successfully.\n", daemonID)
			return nil
		},
	}

	return cmd
}
