package cmdlog

import (
	"fmt"
	"os"
	"strings"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// LogOptions holds the dependencies injected into log commands.
type LogOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdLog returns the parent "log" command with all subcommands.
func NewCmdLog(opts *LogOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "log",
		Short: "Manage server logs",
		Long:  "View and clear server logs (nginx, php, mysql, etc.).",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newGetCmd(opts, &serverID))
	cmd.AddCommand(newClearCmd(opts, &serverID))

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *LogOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Get a server log by key (nginx, php, mysql, etc.)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/logs/%s", org, *serverID, args[0])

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
// clear
// --------------------------------------------------------------------------

func newClearCmd(opts *LogOptions, serverID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "clear <key>",
		Short: "Clear a server log by key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logKey := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to clear log %s? [y/N]: ", logKey)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/logs/%s", org, *serverID, logKey))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Log %s cleared successfully.\n", logKey)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
