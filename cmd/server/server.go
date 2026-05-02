package server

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

// ServerOptions holds the dependencies injected into server commands.
type ServerOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdServer returns the parent "server" command with all subcommands.
func NewCmdServer(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage Laravel Forge servers",
		Long:  "List, inspect, create, delete, reboot servers and view server events.",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newRebootCmd(opts))
	cmd.AddCommand(newEventsCmd(opts))
	cmd.AddCommand(newKeyGetCmd(opts))
	cmd.AddCommand(newKeyUpdateCmd(opts))
	cmd.AddCommand(newNetworkCmd(opts))
	cmd.AddCommand(newEventGetCmd(opts))
	cmd.AddCommand(newEventOutputCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all servers in the organization",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers?include=tags", org)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "tags", "ip_address", "php_version", "ubuntu_version", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <serverId>",
		Short: "Get details of a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s?include=tags", org, serverID)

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

func newCreateCmd(opts *ServerOptions) *cobra.Command {
	var (
		name         string
		provider     string
		credential   int
		serverType   string
		region       string
		size         string
		phpVersion   string
		database     string
		databaseName string
		tags         []string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers", org)

			payload := map[string]interface{}{
				"name":          name,
				"provider":      provider,
				"credential_id": credential,
				"type":          serverType,
				"region":        region,
				"size":          size,
				"php_version":   phpVersion,
				"database":      database,
				"database_name": databaseName,
			}
			if len(tags) > 0 {
				payload["tags"] = tags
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

	cmd.Flags().StringVar(&name, "name", "", "Server name")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&provider, "provider", "", "Server provider (e.g. ocean2, aws, ...)")
	_ = cmd.MarkFlagRequired("provider")
	cmd.Flags().IntVar(&credential, "credential", 0, "Credential ID for the provider")
	_ = cmd.MarkFlagRequired("credential")
	cmd.Flags().StringVar(&serverType, "type", "app", "Server type")
	cmd.Flags().StringVar(&region, "region", "", "Server region")
	_ = cmd.MarkFlagRequired("region")
	cmd.Flags().StringVar(&size, "size", "", "Server size")
	_ = cmd.MarkFlagRequired("size")
	cmd.Flags().StringVar(&phpVersion, "php-version", "php84", "PHP version")
	cmd.Flags().StringVar(&database, "database", "mysql8", "Database type")
	cmd.Flags().StringVar(&databaseName, "database-name", "forge", "Database name")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "Tags to assign (e.g. production,web)")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *ServerOptions) *cobra.Command {
	var (
		name             string
		ipAddress        string
		privateIPAddress string
		timezone         string
		tags             []string
	)

	cmd := &cobra.Command{
		Use:   "update <serverId>",
		Short: "Update a server's details (name, IP, timezone, tags)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s", org, serverID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
			}
			if cmd.Flags().Changed("ip-address") {
				payload["ip_address"] = ipAddress
			}
			if cmd.Flags().Changed("private-ip-address") {
				payload["private_ip_address"] = privateIPAddress
			}
			if cmd.Flags().Changed("timezone") {
				payload["timezone"] = timezone
			}
			if cmd.Flags().Changed("tags") {
				payload["tags"] = tags
			}

			if len(payload) == 0 {
				return fmt.Errorf("aucun champ à mettre à jour. Utilisez --name, --ip-address, --timezone, ou --tags")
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

	cmd.Flags().StringVar(&name, "name", "", "Server name")
	cmd.Flags().StringVar(&ipAddress, "ip-address", "", "IP address")
	cmd.Flags().StringVar(&privateIPAddress, "private-ip-address", "", "Private IP address")
	cmd.Flags().StringVar(&timezone, "timezone", "", "Timezone (e.g. Europe/Paris)")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "Tags (e.g. production,web)")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *ServerOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <serverId>",
		Short: "Delete a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serverID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete server %s? [y/N]: ", serverID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%s", org, serverID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Server %s deleted successfully.\n", serverID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// reboot
// --------------------------------------------------------------------------

func newRebootCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reboot <serverId>",
		Short: "Reboot a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/actions", org, serverID)

			payload := map[string]string{"action": "reboot"}
			_, err = client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Server %s reboot initiated successfully.\n", serverID)
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// events
// --------------------------------------------------------------------------

func newEventsCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events <serverId>",
		Short: "List events for a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/events", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// key-get
// --------------------------------------------------------------------------

func newKeyGetCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key-get <serverId>",
		Short: "Get the SSH key of a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/key", org, serverID)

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
// key-update
// --------------------------------------------------------------------------

func newKeyUpdateCmd(opts *ServerOptions) *cobra.Command {
	var key string

	cmd := &cobra.Command{
		Use:   "key-update <serverId>",
		Short: "Update the SSH key of a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/key", org, serverID)

			payload := map[string]interface{}{
				"key": key,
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

	cmd.Flags().StringVar(&key, "key", "", "Public key (required)")
	_ = cmd.MarkFlagRequired("key")

	return cmd
}

// --------------------------------------------------------------------------
// network
// --------------------------------------------------------------------------

func newNetworkCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "network <serverId>",
		Short: "Get network information for a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/network", org, serverID)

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
// event-get
// --------------------------------------------------------------------------

func newEventGetCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event-get <serverId> <eventId>",
		Short: "Get details of a server event",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			eventID := args[1]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/events/%s", org, serverID, eventID)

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
// event-output
// --------------------------------------------------------------------------

func newEventOutputCmd(opts *ServerOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event-output <serverId> <eventId>",
		Short: "Get the output of a server event",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID := args[0]
			eventID := args[1]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%s/events/%s/output", org, serverID, eventID)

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
