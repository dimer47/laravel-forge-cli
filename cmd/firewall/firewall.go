package firewall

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

// FirewallOptions holds the dependencies injected into firewall commands.
type FirewallOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdFirewall returns the parent "firewall" command with all subcommands.
func NewCmdFirewall(opts *FirewallOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "firewall",
		Short: "Manage firewall rules on a server",
		Long:  "List, inspect, create, and delete firewall rules on a server.",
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

func newListCmd(opts *FirewallOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all firewall rules on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "port", "ip_address", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *FirewallOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <ruleId>",
		Short: "Get details of a firewall rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			ruleID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules/%s", org, serverID, ruleID)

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

func newCreateCmd(opts *FirewallOptions) *cobra.Command {
	var (
		name      string
		port      int
		ipAddress string
		ruleType  string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new firewall rule",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules", org, serverID)

			payload := map[string]interface{}{
				"name": name,
				"port": port,
				"type": ruleType,
			}
			if ipAddress != "" {
				payload["ip_address"] = ipAddress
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

	cmd.Flags().StringVar(&name, "name", "", "Name of the firewall rule (required)")
	cmd.Flags().IntVar(&port, "port", 0, "Port number (required)")
	cmd.Flags().StringVar(&ipAddress, "ip-address", "", "IP address to allow/deny (default: any)")
	cmd.Flags().StringVar(&ruleType, "type", "allow", "Rule type: allow or deny")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("port")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *FirewallOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <ruleId>",
		Short: "Delete a firewall rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ruleID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete firewall rule %s? [y/N]: ", ruleID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules/%s", org, serverID, ruleID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Firewall rule %s deleted successfully.\n", ruleID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
