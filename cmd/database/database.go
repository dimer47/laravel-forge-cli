package database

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

// DatabaseOptions holds the dependencies injected into database commands.
type DatabaseOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdDatabase returns the parent "database" command with all subcommands.
func NewCmdDatabase(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "database",
		Short: "Manage database schemas and users",
		Long:  "List, create, and delete database schemas and users on a server.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID (required)")
	_ = cmd.MarkPersistentFlagRequired("server")

	// Sub-groups
	cmd.AddCommand(newSchemaCmd(opts))
	cmd.AddCommand(newUserCmd(opts))
	cmd.AddCommand(newPasswordResetCmd(opts))
	cmd.AddCommand(newSyncCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// schema (parent)
// --------------------------------------------------------------------------

func newSchemaCmd(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Manage database schemas",
	}

	cmd.AddCommand(newSchemaListCmd(opts))
	cmd.AddCommand(newSchemaCreateCmd(opts))
	cmd.AddCommand(newSchemaDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// schema list
// --------------------------------------------------------------------------

func newSchemaListCmd(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all database schemas on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/schemas", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// schema create
// --------------------------------------------------------------------------

func newSchemaCreateCmd(opts *DatabaseOptions) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new database schema",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/schemas", org, serverID)

			payload := map[string]interface{}{
				"name": name,
			}
			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Post(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(respBody)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Name of the database schema (required)")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

// --------------------------------------------------------------------------
// schema delete
// --------------------------------------------------------------------------

func newSchemaDeleteCmd(opts *DatabaseOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a database schema",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			schemaID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete schema %s? [y/N]: ", schemaID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/schemas/%s", org, serverID, schemaID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Schema %s deleted successfully.\n", schemaID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// user (parent)
// --------------------------------------------------------------------------

func newUserCmd(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage database users",
	}

	cmd.AddCommand(newUserListCmd(opts))
	cmd.AddCommand(newUserCreateCmd(opts))
	cmd.AddCommand(newUserUpdateCmd(opts))
	cmd.AddCommand(newUserDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// user list
// --------------------------------------------------------------------------

func newUserListCmd(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all database users on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/users", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// user create
// --------------------------------------------------------------------------

func newUserCreateCmd(opts *DatabaseOptions) *cobra.Command {
	var (
		name      string
		password  string
		databases []string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new database user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/users", org, serverID)

			payload := map[string]interface{}{
				"name":     name,
				"password": password,
			}
			if len(databases) > 0 {
				payload["databases"] = databases
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Post(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(respBody)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Name of the database user (required)")
	cmd.Flags().StringVar(&password, "password", "", "Password for the database user (required)")
	cmd.Flags().StringSliceVar(&databases, "databases", nil, "Databases to grant access to (optional)")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("password")

	return cmd
}

// --------------------------------------------------------------------------
// user update
// --------------------------------------------------------------------------

func newUserUpdateCmd(opts *DatabaseOptions) *cobra.Command {
	var databases []string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a database user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID := args[0]

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/users/%s", org, serverID, userID)

			payload := map[string]interface{}{
				"databases": databases,
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Put(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(respBody)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().StringSliceVar(&databases, "databases", nil, "Databases to grant access to")

	return cmd
}

// --------------------------------------------------------------------------
// user delete
// --------------------------------------------------------------------------

func newUserDeleteCmd(opts *DatabaseOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a database user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			userID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete user %s? [y/N]: ", userID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/users/%s", org, serverID, userID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "User %s deleted successfully.\n", userID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// password-reset
// --------------------------------------------------------------------------

func newPasswordResetCmd(opts *DatabaseOptions) *cobra.Command {
	var user int

	cmd := &cobra.Command{
		Use:   "password-reset",
		Short: "Reset a database user password",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/password", org, serverID)

			payload := map[string]interface{}{
				"user": user,
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Put(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			result, err := api.ExtractData(respBody)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			return output.Print(format, result, nil)
		},
	}

	cmd.Flags().IntVar(&user, "user", 0, "Database user ID (required)")
	_ = cmd.MarkFlagRequired("user")

	return cmd
}

// --------------------------------------------------------------------------
// sync
// --------------------------------------------------------------------------

func newSyncCmd(opts *DatabaseOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Synchronize database schemas",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/database/schemas/synchronizations", org, serverID)

			_, err = client.Post(path, nil)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Database schema synchronization initiated successfully.\n")
			return nil
		},
	}

	return cmd
}
