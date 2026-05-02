package environment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// EnvironmentOptions holds the dependencies injected into environment commands.
type EnvironmentOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdEnvironment returns the parent "environment" command with all subcommands.
func NewCmdEnvironment(opts *EnvironmentOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "environment",
		Short: "Manage the environment file for a site",
		Long:  "Get and update the .env file for a site.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newUpdateCmd(opts, &serverID, &siteID))

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *EnvironmentOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get the environment file content",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/environment", org, *serverID, *siteID)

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
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *EnvironmentOptions, serverID *int, siteID *int) *cobra.Command {
	var (
		content string
		file    string
	)

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update the environment file",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Resolve content: --file takes precedence over --content
			envContent := content
			if file != "" {
				fileData, err := os.ReadFile(file)
				if err != nil {
					return fmt.Errorf("reading file %s: %w", file, err)
				}
				envContent = string(fileData)
			}

			if envContent == "" {
				return fmt.Errorf("either --content or --file must be provided")
			}

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/environment", org, *serverID, *siteID)

			payload := map[string]interface{}{
				"content": envContent,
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

	cmd.Flags().StringVar(&content, "content", "", "Environment file content")
	cmd.Flags().StringVar(&file, "file", "", "Path to a file to read the environment content from")

	return cmd
}
