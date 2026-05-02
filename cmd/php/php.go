package php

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

// PhpOptions holds the dependencies injected into php commands.
type PhpOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdPhp returns the parent "php" command with all subcommands.
func NewCmdPhp(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "php",
		Short: "Manage PHP versions and configuration on a server",
		Long:  "Manage PHP versions, CLI/FPM/pool configs, opcache, upload size, and execution time.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	// versions sub-group
	versionsCmd := &cobra.Command{
		Use:   "versions",
		Short: "Manage PHP versions",
	}
	versionsCmd.AddCommand(newVersionsListCmd(opts))
	versionsCmd.AddCommand(newVersionsGetCmd(opts))
	versionsCmd.AddCommand(newVersionsInstallCmd(opts))
	versionsCmd.AddCommand(newVersionsUpdateCmd(opts))
	versionsCmd.AddCommand(newVersionsRemoveCmd(opts))
	cmd.AddCommand(versionsCmd)

	cmd.AddCommand(newCliVersionCmd(opts))
	cmd.AddCommand(newCliVersionUpdateCmd(opts))
	cmd.AddCommand(newSiteVersionCmd(opts))
	cmd.AddCommand(newSiteVersionUpdateCmd(opts))
	cmd.AddCommand(newFpmConfigCmd(opts))
	cmd.AddCommand(newFpmConfigUpdateCmd(opts))
	cmd.AddCommand(newCliConfigCmd(opts))
	cmd.AddCommand(newCliConfigUpdateCmd(opts))
	cmd.AddCommand(newPoolConfigCmd(opts))
	cmd.AddCommand(newPoolConfigUpdateCmd(opts))
	cmd.AddCommand(newOpcacheCmd(opts))
	cmd.AddCommand(newOpcacheEnableCmd(opts))
	cmd.AddCommand(newOpcacheDisableCmd(opts))
	cmd.AddCommand(newMaxUploadSizeCmd(opts))
	cmd.AddCommand(newMaxUploadSizeUpdateCmd(opts))
	cmd.AddCommand(newMaxExecutionTimeCmd(opts))
	cmd.AddCommand(newMaxExecutionTimeUpdateCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// versions list
// --------------------------------------------------------------------------

func newVersionsListCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all PHP versions on the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions", org, serverID)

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
// versions get
// --------------------------------------------------------------------------

func newVersionsGetCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <phpVersion>",
		Short: "Get details of a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s", org, serverID, phpVersion)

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
// versions install
// --------------------------------------------------------------------------

func newVersionsInstallCmd(opts *PhpOptions) *cobra.Command {
	var version string

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install a PHP version on the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions", org, serverID)

			payload := map[string]interface{}{
				"version": version,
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

	cmd.Flags().StringVar(&version, "version", "", "PHP version to install (e.g. php84)")
	_ = cmd.MarkFlagRequired("version")

	return cmd
}

// --------------------------------------------------------------------------
// versions update
// --------------------------------------------------------------------------

func newVersionsUpdateCmd(opts *PhpOptions) *cobra.Command {
	var status string

	cmd := &cobra.Command{
		Use:   "update <phpVersion>",
		Short: "Update a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s", org, serverID, phpVersion)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("status") {
				payload["status"] = status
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

	cmd.Flags().StringVar(&status, "status", "", "Status to set")

	return cmd
}

// --------------------------------------------------------------------------
// versions remove
// --------------------------------------------------------------------------

func newVersionsRemoveCmd(opts *PhpOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "remove <phpVersion>",
		Short: "Remove a PHP version from the server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			phpVersion := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to remove PHP version %s? [y/N]: ", phpVersion)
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
			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s", org, serverID, phpVersion))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "PHP version %s removed successfully.\n", phpVersion)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// cli-version
// --------------------------------------------------------------------------

func newCliVersionCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cli-version",
		Short: "Get the current PHP CLI version",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/cli-version", org, serverID)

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
// cli-version-update
// --------------------------------------------------------------------------

func newCliVersionUpdateCmd(opts *PhpOptions) *cobra.Command {
	var version string

	cmd := &cobra.Command{
		Use:   "cli-version-update",
		Short: "Update the PHP CLI version",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/cli-version", org, serverID)

			payload := map[string]interface{}{
				"version": version,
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

	cmd.Flags().StringVar(&version, "version", "", "PHP version to set as CLI default")
	_ = cmd.MarkFlagRequired("version")

	return cmd
}

// --------------------------------------------------------------------------
// site-version
// --------------------------------------------------------------------------

func newSiteVersionCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site-version",
		Short: "Get the PHP version used by a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/site-version", org, serverID)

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
// site-version-update
// --------------------------------------------------------------------------

func newSiteVersionUpdateCmd(opts *PhpOptions) *cobra.Command {
	var (
		version string
		siteID  int
	)

	cmd := &cobra.Command{
		Use:   "site-version-update",
		Short: "Update the PHP version for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/site-version", org, serverID)

			payload := map[string]interface{}{
				"version": version,
				"site_id": siteID,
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

	cmd.Flags().StringVar(&version, "version", "", "PHP version to set for the site")
	_ = cmd.MarkFlagRequired("version")
	cmd.Flags().IntVar(&siteID, "site-id", 0, "Site ID")
	_ = cmd.MarkFlagRequired("site-id")

	return cmd
}

// --------------------------------------------------------------------------
// fpm-config
// --------------------------------------------------------------------------

func newFpmConfigCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fpm-config <phpVersion>",
		Short: "Get the FPM configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/fpm", org, serverID, phpVersion)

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
// fpm-config-update
// --------------------------------------------------------------------------

func newFpmConfigUpdateCmd(opts *PhpOptions) *cobra.Command {
	var content string

	cmd := &cobra.Command{
		Use:   "fpm-config-update <phpVersion>",
		Short: "Update the FPM configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/fpm", org, serverID, phpVersion)

			payload := map[string]interface{}{
				"content": content,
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

	cmd.Flags().StringVar(&content, "content", "", "FPM configuration content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// cli-config
// --------------------------------------------------------------------------

func newCliConfigCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cli-config <phpVersion>",
		Short: "Get the CLI configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/cli", org, serverID, phpVersion)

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
// cli-config-update
// --------------------------------------------------------------------------

func newCliConfigUpdateCmd(opts *PhpOptions) *cobra.Command {
	var content string

	cmd := &cobra.Command{
		Use:   "cli-config-update <phpVersion>",
		Short: "Update the CLI configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/cli", org, serverID, phpVersion)

			payload := map[string]interface{}{
				"content": content,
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

	cmd.Flags().StringVar(&content, "content", "", "CLI configuration content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// pool-config
// --------------------------------------------------------------------------

func newPoolConfigCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pool-config <phpVersion>",
		Short: "Get the pool configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/pool", org, serverID, phpVersion)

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
// pool-config-update
// --------------------------------------------------------------------------

func newPoolConfigUpdateCmd(opts *PhpOptions) *cobra.Command {
	var content string

	cmd := &cobra.Command{
		Use:   "pool-config-update <phpVersion>",
		Short: "Update the pool configuration for a PHP version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			phpVersion := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/versions/%s/configs/pool", org, serverID, phpVersion)

			payload := map[string]interface{}{
				"content": content,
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

	cmd.Flags().StringVar(&content, "content", "", "Pool configuration content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// opcache
// --------------------------------------------------------------------------

func newOpcacheCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "opcache",
		Short: "Get OPcache status",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/opcache", org, serverID)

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
// opcache-enable
// --------------------------------------------------------------------------

func newOpcacheEnableCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "opcache-enable",
		Short: "Enable OPcache on the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/opcache", org, serverID)

			body, err := client.Post(path, nil)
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

	return cmd
}

// --------------------------------------------------------------------------
// opcache-disable
// --------------------------------------------------------------------------

func newOpcacheDisableCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "opcache-disable",
		Short: "Disable OPcache on the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/php/opcache", org, serverID))
			if err != nil {
				return err
			}

			fmt.Fprintln(os.Stderr, "OPcache disabled successfully.")
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// max-upload-size
// --------------------------------------------------------------------------

func newMaxUploadSizeCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "max-upload-size",
		Short: "Get the maximum upload size",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/max-upload-size", org, serverID)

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
// max-upload-size-update
// --------------------------------------------------------------------------

func newMaxUploadSizeUpdateCmd(opts *PhpOptions) *cobra.Command {
	var size int

	cmd := &cobra.Command{
		Use:   "max-upload-size-update",
		Short: "Update the maximum upload size",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/max-upload-size", org, serverID)

			payload := map[string]interface{}{
				"size": size,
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

	cmd.Flags().IntVar(&size, "size", 0, "Maximum upload size in MB")
	_ = cmd.MarkFlagRequired("size")

	return cmd
}

// --------------------------------------------------------------------------
// max-execution-time
// --------------------------------------------------------------------------

func newMaxExecutionTimeCmd(opts *PhpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "max-execution-time",
		Short: "Get the maximum execution time",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/max-execution-time", org, serverID)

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
// max-execution-time-update
// --------------------------------------------------------------------------

func newMaxExecutionTimeUpdateCmd(opts *PhpOptions) *cobra.Command {
	var execTime int

	cmd := &cobra.Command{
		Use:   "max-execution-time-update",
		Short: "Update the maximum execution time",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/php/max-execution-time", org, serverID)

			payload := map[string]interface{}{
				"time": execTime,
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

	cmd.Flags().IntVar(&execTime, "time", 0, "Maximum execution time in seconds")
	_ = cmd.MarkFlagRequired("time")

	return cmd
}
