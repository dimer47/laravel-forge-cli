package ssh_key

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

// SSHKeyOptions holds the dependencies injected into ssh-key commands.
type SSHKeyOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdSSHKey returns the parent "ssh-key" command with all subcommands.
func NewCmdSSHKey(opts *SSHKeyOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssh-key",
		Short: "Manage SSH keys on a server",
		Long:  "List, inspect, create, and delete SSH keys on a server.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID (required)")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *SSHKeyOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all SSH keys on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys", org, serverID)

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
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *SSHKeyOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <keyId>",
		Short: "Get details of an SSH key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			keyID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys/%s", org, serverID, keyID)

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

func newCreateCmd(opts *SSHKeyOptions) *cobra.Command {
	var (
		name     string
		key      string
		username string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Add an SSH key to a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys", org, serverID)

			payload := map[string]interface{}{
				"name":     name,
				"key":      key,
				"username": username,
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

	cmd.Flags().StringVar(&name, "name", "", "Name of the SSH key (required)")
	cmd.Flags().StringVar(&key, "key", "", "Public key content (required)")
	cmd.Flags().StringVar(&username, "username", "forge", "Username for the key")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("key")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *SSHKeyOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <keyId>",
		Short: "Delete an SSH key from a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			keyID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete SSH key %s? [y/N]: ", keyID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys/%s", org, serverID, keyID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "SSH key %s deleted successfully.\n", keyID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
