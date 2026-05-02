package redirect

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

// RedirectOptions holds the dependencies injected into redirect commands.
type RedirectOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdRedirect returns the parent "redirect" command with all subcommands.
func NewCmdRedirect(opts *RedirectOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "redirect",
		Short: "Manage redirect rules",
		Long:  "List, inspect, create, and delete redirect rules for a site.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newCreateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID, &siteID))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *RedirectOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all redirect rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules", org, *serverID, *siteID)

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

func newGetCmd(opts *RedirectOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a redirect rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules/%s", org, *serverID, *siteID, args[0])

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

func newCreateCmd(opts *RedirectOptions, serverID *int, siteID *int) *cobra.Command {
	var (
		from         string
		to           string
		redirectType string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a redirect rule",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules", org, *serverID, *siteID)

			payload := map[string]interface{}{
				"from": from,
				"to":   to,
				"type": redirectType,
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

	cmd.Flags().StringVar(&from, "from", "", "Source path")
	_ = cmd.MarkFlagRequired("from")
	cmd.Flags().StringVar(&to, "to", "", "Destination path")
	_ = cmd.MarkFlagRequired("to")
	cmd.Flags().StringVar(&redirectType, "type", "redirect", "Redirect type (redirect or permanent)")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *RedirectOptions, serverID *int, siteID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a redirect rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ruleID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete redirect rule %s? [y/N]: ", ruleID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules/%s", org, *serverID, *siteID, ruleID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Redirect rule %s deleted successfully.\n", ruleID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
