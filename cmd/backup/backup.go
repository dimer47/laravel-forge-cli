package backup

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

// BackupOptions holds the dependencies injected into backup commands.
type BackupOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdBackup returns the parent "backup" command with all subcommands.
func NewCmdBackup(opts *BackupOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Manage database backups",
		Long:  "Manage database backup configurations and backup instances on a server.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newConfigCmd(opts, &serverID))
	cmd.AddCommand(newInstanceCmd(opts, &serverID))

	return cmd
}

// --------------------------------------------------------------------------
// config (sub-group)
// --------------------------------------------------------------------------

func newConfigCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage backup configurations",
	}

	cmd.AddCommand(newConfigListCmd(opts, serverID))
	cmd.AddCommand(newConfigGetCmd(opts, serverID))
	cmd.AddCommand(newConfigCreateCmd(opts, serverID))
	cmd.AddCommand(newConfigUpdateCmd(opts, serverID))
	cmd.AddCommand(newConfigDeleteCmd(opts, serverID))

	return cmd
}

func newConfigListCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all backup configurations",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups", org, *serverID)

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

func newConfigGetCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a backup configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s", org, *serverID, args[0])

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

func newConfigCreateCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	var (
		providerID int
		databases  []string
		frequency  string
		email      string
		retention  int
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a backup configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups", org, *serverID)

			payload := map[string]interface{}{
				"provider_id": providerID,
			}
			if len(databases) > 0 {
				payload["databases"] = databases
			}
			if frequency != "" {
				payload["frequency"] = frequency
			}
			if email != "" {
				payload["email"] = email
			}
			if retention > 0 {
				payload["retention"] = retention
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

	cmd.Flags().IntVar(&providerID, "provider-id", 0, "Storage provider ID")
	_ = cmd.MarkFlagRequired("provider-id")
	cmd.Flags().StringSliceVar(&databases, "databases", nil, "Databases to back up")
	cmd.Flags().StringVar(&frequency, "frequency", "", "Backup frequency")
	cmd.Flags().StringVar(&email, "email", "", "Notification email")
	cmd.Flags().IntVar(&retention, "retention", 0, "Retention count")

	return cmd
}

func newConfigUpdateCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	var (
		providerID int
		databases  []string
		frequency  string
		email      string
		retention  int
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a backup configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s", org, *serverID, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("provider-id") {
				payload["provider_id"] = providerID
			}
			if cmd.Flags().Changed("databases") {
				payload["databases"] = databases
			}
			if cmd.Flags().Changed("frequency") {
				payload["frequency"] = frequency
			}
			if cmd.Flags().Changed("email") {
				payload["email"] = email
			}
			if cmd.Flags().Changed("retention") {
				payload["retention"] = retention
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

	cmd.Flags().IntVar(&providerID, "provider-id", 0, "Storage provider ID")
	cmd.Flags().StringSliceVar(&databases, "databases", nil, "Databases to back up")
	cmd.Flags().StringVar(&frequency, "frequency", "", "Backup frequency")
	cmd.Flags().StringVar(&email, "email", "", "Notification email")
	cmd.Flags().IntVar(&retention, "retention", 0, "Retention count")

	return cmd
}

func newConfigDeleteCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a backup configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete backup configuration %s? [y/N]: ", configID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s", org, *serverID, configID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Backup configuration %s deleted successfully.\n", configID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// instance (sub-group)
// --------------------------------------------------------------------------

func newInstanceCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "instance",
		Short: "Manage backup instances",
	}

	cmd.AddCommand(newInstanceListCmd(opts, serverID))
	cmd.AddCommand(newInstanceGetCmd(opts, serverID))
	cmd.AddCommand(newInstanceCreateCmd(opts, serverID))
	cmd.AddCommand(newInstanceDeleteCmd(opts, serverID))
	cmd.AddCommand(newInstanceRestoreCmd(opts, serverID))

	return cmd
}

func newInstanceListCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <configId>",
		Short: "List backup instances for a configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s/instances", org, *serverID, args[0])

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

func newInstanceGetCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <configId> <backupId>",
		Short: "Get a backup instance",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s/instances/%s", org, *serverID, args[0], args[1])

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

func newInstanceCreateCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <configId>",
		Short: "Create a backup instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s/instances", org, *serverID, args[0])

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

func newInstanceDeleteCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <configId> <backupId>",
		Short: "Delete a backup instance",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			configID := args[0]
			backupID := args[1]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete backup instance %s? [y/N]: ", backupID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s/instances/%s", org, *serverID, configID, backupID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Backup instance %s deleted successfully.\n", backupID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

func newInstanceRestoreCmd(opts *BackupOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restore <configId> <backupId>",
		Short: "Restore a backup instance",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%s/instances/%s/restores", org, *serverID, args[0], args[1])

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
