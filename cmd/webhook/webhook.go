package webhook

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

// WebhookOptions holds the dependencies injected into webhook commands.
type WebhookOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdWebhook returns the parent "webhook" command with all subcommands.
func NewCmdWebhook(opts *WebhookOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage deployment webhooks for a site",
	}

	cmd.PersistentFlags().Int("server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().Int("site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *WebhookOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all webhooks for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/webhooks", org, serverID, siteID)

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

func newGetCmd(opts *WebhookOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get details of a webhook",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			webhookID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/webhooks/%s", org, serverID, siteID, webhookID)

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

func newCreateCmd(opts *WebhookOptions) *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new webhook",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/webhooks", org, serverID, siteID)

			payload := map[string]string{"url": url}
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

	cmd.Flags().StringVar(&url, "url", "", "Webhook URL")
	_ = cmd.MarkFlagRequired("url")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *WebhookOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a webhook",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			webhookID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete webhook %s? [y/N]: ", webhookID)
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
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/webhooks/%s", org, serverID, siteID, webhookID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Webhook %s deleted successfully.\n", webhookID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
