package npm_credential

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

// NpmCredentialOptions holds the dependencies injected into npm-credential commands.
type NpmCredentialOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdNpmCredential returns the parent "npm-credential" command with all subcommands.
func NewCmdNpmCredential(opts *NpmCredentialOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "npm-credential",
		Short: "Manage NPM credentials for a site",
	}

	cmd.PersistentFlags().Int("server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().Int("site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *NpmCredentialOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all NPM credentials for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/npm/credentials", org, serverID, siteID)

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

func newGetCmd(opts *NpmCredentialOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <registry>",
		Short: "Get an NPM credential by registry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			registry := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/npm/credentials/%s", org, serverID, siteID, registry)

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

func newCreateCmd(opts *NpmCredentialOptions) *cobra.Command {
	var (
		registry string
		token    string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new NPM credential",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/npm/credentials", org, serverID, siteID)

			payload := map[string]string{
				"registry": registry,
				"token":    token,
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

	cmd.Flags().StringVar(&registry, "registry", "", "NPM registry URL")
	_ = cmd.MarkFlagRequired("registry")
	cmd.Flags().StringVar(&token, "token", "", "Authentication token")
	_ = cmd.MarkFlagRequired("token")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *NpmCredentialOptions) *cobra.Command {
	var token string

	cmd := &cobra.Command{
		Use:   "update <registry>",
		Short: "Update an NPM credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			registry := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/npm/credentials/%s", org, serverID, siteID, registry)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("token") {
				payload["token"] = token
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

	cmd.Flags().StringVar(&token, "token", "", "Authentication token")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *NpmCredentialOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <registry>",
		Short: "Delete an NPM credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			registry := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete credential for %s? [y/N]: ", registry)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/npm/credentials/%s", org, serverID, siteID, registry))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "NPM credential for %s deleted successfully.\n", registry)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
