package security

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

// SecurityOptions holds the dependencies injected into security commands.
type SecurityOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdSecurity returns the parent "security" command with all subcommands.
func NewCmdSecurity(opts *SecurityOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "security",
		Short: "Manage security rules",
		Long:  "List, inspect, create, update, and delete security rules for a site.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newCreateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newUpdateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID, &siteID))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *SecurityOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all security rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules", org, *serverID, *siteID)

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

func newGetCmd(opts *SecurityOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a security rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules/%s", org, *serverID, *siteID, args[0])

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

func newCreateCmd(opts *SecurityOptions, serverID *int, siteID *int) *cobra.Command {
	var (
		name        string
		path_       string
		credentials []string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a security rule",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules", org, *serverID, *siteID)

			payload := map[string]interface{}{
				"name": name,
				"path": path_,
			}
			if len(credentials) > 0 {
				payload["credentials"] = credentials
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Post(apiPath, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&name, "name", "", "Rule name")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&path_, "path", "", "Protected path")
	_ = cmd.MarkFlagRequired("path")
	cmd.Flags().StringSliceVar(&credentials, "credentials", nil, "Credentials in user:password format")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *SecurityOptions, serverID *int, siteID *int) *cobra.Command {
	var (
		name        string
		path_       string
		credentials []string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a security rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules/%s", org, *serverID, *siteID, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
			}
			if cmd.Flags().Changed("path") {
				payload["path"] = path_
			}
			if cmd.Flags().Changed("credentials") {
				payload["credentials"] = credentials
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Put(apiPath, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&name, "name", "", "Rule name")
	cmd.Flags().StringVar(&path_, "path", "", "Protected path")
	cmd.Flags().StringSliceVar(&credentials, "credentials", nil, "Credentials in user:password format")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *SecurityOptions, serverID *int, siteID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a security rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ruleID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete security rule %s? [y/N]: ", ruleID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules/%s", org, *serverID, *siteID, ruleID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Security rule %s deleted successfully.\n", ruleID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
