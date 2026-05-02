package storage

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

// StorageOptions holds the dependencies injected into storage commands.
type StorageOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdStorage returns the parent "storage" command with all subcommands.
func NewCmdStorage(opts *StorageOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "storage",
		Short: "Manage storage providers",
		Long:  "List, inspect, create, update, and delete storage providers.",
	}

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

func newListCmd(opts *StorageOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all storage providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/storage-providers", org)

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

func newGetCmd(opts *StorageOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a storage provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/storage-providers/%s", org, args[0])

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

func newCreateCmd(opts *StorageOptions) *cobra.Command {
	var (
		provider    string
		credentials string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a storage provider",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/storage-providers", org)

			// Parse credentials JSON string into a map.
			var creds interface{}
			if err := json.Unmarshal([]byte(credentials), &creds); err != nil {
				return fmt.Errorf("parsing credentials JSON: %w", err)
			}

			payload := map[string]interface{}{
				"provider":    provider,
				"credentials": creds,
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

	cmd.Flags().StringVar(&provider, "provider", "", "Storage provider type")
	_ = cmd.MarkFlagRequired("provider")
	cmd.Flags().StringVar(&credentials, "credentials", "", "Credentials as JSON string")
	_ = cmd.MarkFlagRequired("credentials")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *StorageOptions) *cobra.Command {
	var (
		provider    string
		credentials string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a storage provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/storage-providers/%s", org, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("provider") {
				payload["provider"] = provider
			}
			if cmd.Flags().Changed("credentials") {
				var creds interface{}
				if err := json.Unmarshal([]byte(credentials), &creds); err != nil {
					return fmt.Errorf("parsing credentials JSON: %w", err)
				}
				payload["credentials"] = creds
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

	cmd.Flags().StringVar(&provider, "provider", "", "Storage provider type")
	cmd.Flags().StringVar(&credentials, "credentials", "", "Credentials as JSON string")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *StorageOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a storage provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			storageID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete storage provider %s? [y/N]: ", storageID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/storage-providers/%s", org, storageID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Storage provider %s deleted successfully.\n", storageID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
