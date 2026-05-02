package command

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

// CommandOptions holds the dependencies injected into command commands.
type CommandOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdCommand returns the parent "command" command with all subcommands.
func NewCmdCommand(opts *CommandOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "command",
		Short: "Manage site commands",
		Long:  "List, inspect, run, delete commands and view their output.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newRunCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newOutputCmd(opts, &serverID, &siteID))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *CommandOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all commands",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands", org, *serverID, *siteID)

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

func newGetCmd(opts *CommandOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a command",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands/%s", org, *serverID, *siteID, args[0])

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
// run
// --------------------------------------------------------------------------

func newRunCmd(opts *CommandOptions, serverID *int, siteID *int) *cobra.Command {
	var commandStr string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run a command on the site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands", org, *serverID, *siteID)

			payload := map[string]interface{}{
				"command": commandStr,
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

	cmd.Flags().StringVar(&commandStr, "command", "", "Command to run")
	_ = cmd.MarkFlagRequired("command")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *CommandOptions, serverID *int, siteID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a command",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			commandID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete command %s? [y/N]: ", commandID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands/%s", org, *serverID, *siteID, commandID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Command %s deleted successfully.\n", commandID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// output
// --------------------------------------------------------------------------

func newOutputCmd(opts *CommandOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "output <id>",
		Short: "Get the output of a command",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands/%s/output", org, *serverID, *siteID, args[0])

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
