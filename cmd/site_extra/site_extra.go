package site_extra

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

// SiteExtraOptions holds the dependencies injected into site-extra commands.
type SiteExtraOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdSiteExtra returns the parent "site-extra" command with all subcommands.
func NewCmdSiteExtra(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site-extra",
		Short: "Manage site nginx, healthcheck, heartbeats, logs, load-balancing",
	}

	cmd.PersistentFlags().Int("server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().Int("site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newNginxGetCmd(opts))
	cmd.AddCommand(newNginxUpdateCmd(opts))
	cmd.AddCommand(newHealthcheckGetCmd(opts))
	cmd.AddCommand(newHealthcheckUpdateCmd(opts))
	cmd.AddCommand(newHeartbeatCmd(opts))
	cmd.AddCommand(newLogNginxAccessCmd(opts))
	cmd.AddCommand(newLogNginxErrorCmd(opts))
	cmd.AddCommand(newLogApplicationCmd(opts))
	cmd.AddCommand(newLogNginxAccessClearCmd(opts))
	cmd.AddCommand(newLogNginxErrorClearCmd(opts))
	cmd.AddCommand(newLogApplicationClearCmd(opts))
	cmd.AddCommand(newLoadBalancingGetCmd(opts))
	cmd.AddCommand(newLoadBalancingUpdateCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// nginx-get
// --------------------------------------------------------------------------

func newNginxGetCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nginx-get",
		Short: "Get the Nginx configuration for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/nginx", org, serverID, siteID)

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
// nginx-update
// --------------------------------------------------------------------------

func newNginxUpdateCmd(opts *SiteExtraOptions) *cobra.Command {
	var content string

	cmd := &cobra.Command{
		Use:   "nginx-update",
		Short: "Update the Nginx configuration for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/nginx", org, serverID, siteID)

			payload := map[string]string{"content": content}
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

	cmd.Flags().StringVar(&content, "content", "", "Nginx configuration content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// healthcheck-get
// --------------------------------------------------------------------------

func newHealthcheckGetCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "healthcheck-get",
		Short: "Get the healthcheck configuration for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/healthcheck", org, serverID, siteID)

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
// healthcheck-update
// --------------------------------------------------------------------------

func newHealthcheckUpdateCmd(opts *SiteExtraOptions) *cobra.Command {
	var (
		url     string
		enabled bool
	)

	cmd := &cobra.Command{
		Use:   "healthcheck-update",
		Short: "Update the healthcheck configuration for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/healthcheck", org, serverID, siteID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("url") {
				payload["url"] = url
			}
			if cmd.Flags().Changed("enabled") {
				payload["enabled"] = enabled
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

	cmd.Flags().StringVar(&url, "url", "", "Healthcheck URL")
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Enable or disable healthcheck")

	return cmd
}

// --------------------------------------------------------------------------
// heartbeat (parent command)
// --------------------------------------------------------------------------

func newHeartbeatCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "heartbeat",
		Short: "Manage site heartbeats",
	}

	cmd.AddCommand(newHeartbeatListCmd(opts))
	cmd.AddCommand(newHeartbeatGetCmd(opts))
	cmd.AddCommand(newHeartbeatCreateCmd(opts))
	cmd.AddCommand(newHeartbeatUpdateCmd(opts))
	cmd.AddCommand(newHeartbeatDeleteCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// heartbeat list
// --------------------------------------------------------------------------

func newHeartbeatListCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all heartbeats for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/heartbeats", org, serverID, siteID)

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
// heartbeat get
// --------------------------------------------------------------------------

func newHeartbeatGetCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get details of a heartbeat",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			heartbeatID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/heartbeats/%s", org, serverID, siteID, heartbeatID)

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
// heartbeat create
// --------------------------------------------------------------------------

func newHeartbeatCreateCmd(opts *SiteExtraOptions) *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new heartbeat",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/heartbeats", org, serverID, siteID)

			payload := map[string]string{"url": url}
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

	cmd.Flags().StringVar(&url, "url", "", "Heartbeat URL")
	_ = cmd.MarkFlagRequired("url")

	return cmd
}

// --------------------------------------------------------------------------
// heartbeat update
// --------------------------------------------------------------------------

func newHeartbeatUpdateCmd(opts *SiteExtraOptions) *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a heartbeat",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			heartbeatID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/heartbeats/%s", org, serverID, siteID, heartbeatID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("url") {
				payload["url"] = url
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

	cmd.Flags().StringVar(&url, "url", "", "Heartbeat URL")

	return cmd
}

// --------------------------------------------------------------------------
// heartbeat delete
// --------------------------------------------------------------------------

func newHeartbeatDeleteCmd(opts *SiteExtraOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a heartbeat",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			heartbeatID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete heartbeat %s? [y/N]: ", heartbeatID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/heartbeats/%s", org, serverID, siteID, heartbeatID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Heartbeat %s deleted successfully.\n", heartbeatID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// log-nginx-access
// --------------------------------------------------------------------------

func newLogNginxAccessCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log-nginx-access",
		Short: "Get the Nginx access log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/nginx-access", org, serverID, siteID)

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
// log-nginx-error
// --------------------------------------------------------------------------

func newLogNginxErrorCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log-nginx-error",
		Short: "Get the Nginx error log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/nginx-error", org, serverID, siteID)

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
// log-application
// --------------------------------------------------------------------------

func newLogApplicationCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log-application",
		Short: "Get the application log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/application", org, serverID, siteID)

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
// log-nginx-access-clear
// --------------------------------------------------------------------------

func newLogNginxAccessClearCmd(opts *SiteExtraOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "log-nginx-access-clear",
		Short: "Clear the Nginx access log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to clear the Nginx access log? [y/N]: ")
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/nginx-access", org, serverID, siteID))
			if err != nil {
				return err
			}

			fmt.Fprintln(os.Stderr, "Nginx access log cleared successfully.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// log-nginx-error-clear
// --------------------------------------------------------------------------

func newLogNginxErrorClearCmd(opts *SiteExtraOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "log-nginx-error-clear",
		Short: "Clear the Nginx error log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to clear the Nginx error log? [y/N]: ")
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/nginx-error", org, serverID, siteID))
			if err != nil {
				return err
			}

			fmt.Fprintln(os.Stderr, "Nginx error log cleared successfully.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// log-application-clear
// --------------------------------------------------------------------------

func newLogApplicationClearCmd(opts *SiteExtraOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "log-application-clear",
		Short: "Clear the application log for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to clear the application log? [y/N]: ")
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/logs/application", org, serverID, siteID))
			if err != nil {
				return err
			}

			fmt.Fprintln(os.Stderr, "Application log cleared successfully.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// load-balancing-get
// --------------------------------------------------------------------------

func newLoadBalancingGetCmd(opts *SiteExtraOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "load-balancing-get",
		Short: "Get load-balancing nodes for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/load-balancing-nodes", org, serverID, siteID)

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
// load-balancing-update
// --------------------------------------------------------------------------

func newLoadBalancingUpdateCmd(opts *SiteExtraOptions) *cobra.Command {
	var nodes string

	cmd := &cobra.Command{
		Use:   "load-balancing-update",
		Short: "Update load-balancing nodes for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/load-balancing-nodes", org, serverID, siteID)

			// Parse the JSON nodes string into a raw message so it is sent as-is.
			var nodesData json.RawMessage
			if err := json.Unmarshal([]byte(nodes), &nodesData); err != nil {
				return fmt.Errorf("invalid JSON for --nodes: %w", err)
			}

			payload := map[string]json.RawMessage{"nodes": nodesData}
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

	cmd.Flags().StringVar(&nodes, "nodes", "", "Load-balancing nodes as JSON string")
	_ = cmd.MarkFlagRequired("nodes")

	return cmd
}
