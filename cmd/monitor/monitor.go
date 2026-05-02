package monitor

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

// MonitorOptions holds the dependencies injected into monitor commands.
type MonitorOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdMonitor returns the parent "monitor" command with all subcommands.
func NewCmdMonitor(opts *MonitorOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "monitor",
		Short: "Manage server monitors",
		Long:  "List, inspect, create, and delete server monitors.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts, &serverID))
	cmd.AddCommand(newGetCmd(opts, &serverID))
	cmd.AddCommand(newCreateCmd(opts, &serverID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *MonitorOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all monitors",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/monitors", org, *serverID)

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
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *MonitorOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get details of a monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/monitors/%s", org, *serverID, args[0])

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

func newCreateCmd(opts *MonitorOptions, serverID *int) *cobra.Command {
	var (
		monitorType string
		operator    string
		threshold   int
		minutes     int
		notify      string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a monitor",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/monitors", org, *serverID)

			payload := map[string]interface{}{
				"type":      monitorType,
				"operator":  operator,
				"threshold": threshold,
				"minutes":   minutes,
			}
			if notify != "" {
				payload["notify"] = notify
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

	cmd.Flags().StringVar(&monitorType, "type", "", "Monitor type")
	_ = cmd.MarkFlagRequired("type")
	cmd.Flags().StringVar(&operator, "operator", "", "Comparison operator")
	_ = cmd.MarkFlagRequired("operator")
	cmd.Flags().IntVar(&threshold, "threshold", 0, "Threshold value")
	_ = cmd.MarkFlagRequired("threshold")
	cmd.Flags().IntVar(&minutes, "minutes", 0, "Duration in minutes")
	_ = cmd.MarkFlagRequired("minutes")
	cmd.Flags().StringVar(&notify, "notify", "", "Notification target")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *MonitorOptions, serverID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			monitorID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete monitor %s? [y/N]: ", monitorID)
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

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/monitors/%s", org, *serverID, monitorID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Monitor %s deleted successfully.\n", monitorID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
