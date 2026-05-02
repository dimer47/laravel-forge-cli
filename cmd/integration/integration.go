package integration

import (
	"fmt"
	"os"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// IntegrationOptions holds the dependencies injected into integration commands.
type IntegrationOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdIntegration returns the parent "integration" command with all subcommands.
func NewCmdIntegration(opts *IntegrationOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "integration",
		Short: "Manage site integrations",
		Long:  "Manage Horizon, Octane, Reverb, Inertia, Pulse, Laravel Maintenance, and Laravel Scheduler integrations.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "horizon", "horizon", true))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "octane", "octane", true))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "reverb", "reverb", true))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "inertia", "inertia", false))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "pulse", "pulse", false))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "laravel-maintenance", "laravel-maintenance", true))
	cmd.AddCommand(newIntegrationSubCmd(opts, &serverID, &siteID, "laravel-scheduler", "laravel-scheduler", true))

	return cmd
}

// newIntegrationSubCmd generates a sub-command group for a given integration.
// Each integration gets "get", "install", and optionally "remove" sub-commands.
func newIntegrationSubCmd(opts *IntegrationOptions, serverID *int, siteID *int, name string, pathSegment string, hasRemove bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: fmt.Sprintf("Manage %s integration", name),
	}

	cmd.AddCommand(newIntegrationGetCmd(opts, serverID, siteID, name, pathSegment))
	cmd.AddCommand(newIntegrationInstallCmd(opts, serverID, siteID, name, pathSegment))
	if hasRemove {
		cmd.AddCommand(newIntegrationRemoveCmd(opts, serverID, siteID, name, pathSegment))
	}

	return cmd
}

func newIntegrationGetCmd(opts *IntegrationOptions, serverID *int, siteID *int, name string, pathSegment string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: fmt.Sprintf("Get %s integration status", name),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, *serverID, *siteID, pathSegment)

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

func newIntegrationInstallCmd(opts *IntegrationOptions, serverID *int, siteID *int, name string, pathSegment string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: fmt.Sprintf("Install %s integration", name),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, *serverID, *siteID, pathSegment)

			body, err := client.Post(path, nil)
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

func newIntegrationRemoveCmd(opts *IntegrationOptions, serverID *int, siteID *int, name string, pathSegment string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove",
		Short: fmt.Sprintf("Remove %s integration", name),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, *serverID, *siteID, pathSegment)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Integration %s removed successfully.\n", name)
			return nil
		},
	}

	return cmd
}
