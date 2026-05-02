package site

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

// SiteOptions holds the dependencies injected into site commands.
type SiteOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdSite returns the parent "site" command with all subcommands.
func NewCmdSite(opts *SiteOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "site",
		Short: "Manage Laravel Forge sites",
		Long:  "List, inspect, create, update, and delete sites on a server.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newBalancerCreateCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *SiteOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all sites on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "app_type", "php_version", "repository_status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *SiteOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <siteId>",
		Short: "Get details of a site",
		Long:  "Gets details of a site by listing all sites and filtering by ID (Forge API does not support GET on a single site).",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			siteID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()

			// Forge API doesn't support GET /sites/{id} — list all and filter
			body, err := client.Get(fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverID))
			if err != nil {
				return err
			}

			allSites, err := api.ExtractDataArray(body)
			if err != nil {
				return err
			}

			var data interface{}
			for _, site := range allSites {
				id := fmt.Sprintf("%v", site["id"])
				if id == siteID {
					data = site
					break
				}
			}
			if data == nil {
				return fmt.Errorf("site %s not found on server %d", siteID, serverID)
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

func newCreateCmd(opts *SiteOptions) *cobra.Command {
	var (
		domain       string
		projectType  string
		phpVersion   string
		directory    string
		webDirectory string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new site on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverID)

			// Default directory uses the domain
			dir := directory
			if dir == "" {
				dir = fmt.Sprintf("/home/forge/%s", domain)
			}

			payload := map[string]interface{}{
				"domain":        domain,
				"project_type":  projectType,
				"directory":     dir,
				"web_directory": webDirectory,
			}
			if phpVersion != "" {
				payload["php_version"] = phpVersion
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

	cmd.Flags().StringVar(&domain, "domain", "", "Site domain")
	_ = cmd.MarkFlagRequired("domain")
	cmd.Flags().StringVar(&projectType, "project-type", "php", "Project type")
	cmd.Flags().StringVar(&phpVersion, "php-version", "", "PHP version")
	cmd.Flags().StringVar(&directory, "directory", "", "Site directory (default: /home/forge/{domain})")
	cmd.Flags().StringVar(&webDirectory, "web-directory", "/public", "Web directory")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *SiteOptions) *cobra.Command {
	var (
		domain       string
		directory    string
		webDirectory string
		phpVersion   string
	)

	cmd := &cobra.Command{
		Use:   "update <siteId>",
		Short: "Update a site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			siteID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%s", org, serverID, siteID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("domain") {
				payload["domain"] = domain
			}
			if cmd.Flags().Changed("directory") {
				payload["directory"] = directory
			}
			if cmd.Flags().Changed("web-directory") {
				payload["web_directory"] = webDirectory
			}
			if cmd.Flags().Changed("php-version") {
				payload["php_version"] = phpVersion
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

	cmd.Flags().StringVar(&domain, "domain", "", "Site domain")
	cmd.Flags().StringVar(&directory, "directory", "", "Site directory")
	cmd.Flags().StringVar(&webDirectory, "web-directory", "", "Web directory")
	cmd.Flags().StringVar(&phpVersion, "php-version", "", "PHP version")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *SiteOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <siteId>",
		Short: "Delete a site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			siteID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete site %s? [y/N]: ", siteID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%s", org, serverID, siteID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Site %s deleted successfully.\n", siteID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// balancer-create (create site on load balancer)
// --------------------------------------------------------------------------

func newBalancerCreateCmd(opts *SiteOptions) *cobra.Command {
	var (
		method          string
		keepaliveMaxCon int
	)

	cmd := &cobra.Command{
		Use:   "balancer-create",
		Short: "Create a site on the load balancer",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("method") {
				payload["balancer_method"] = method
			}
			if cmd.Flags().Changed("keepalive-max-connections") {
				payload["balancer_keepalive_max_connections"] = keepaliveMaxCon
			}

			data, _ := json.Marshal(payload)
			body, err := client.Post(
				fmt.Sprintf("/orgs/%s/servers/%d/sites/balancer", org, serverID),
				bytes.NewReader(data),
			)
			if err != nil {
				return err
			}

			result, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			return output.Print(opts.GetOutputFormat(), result, nil)
		},
	}

	cmd.Flags().StringVar(&method, "method", "", "Balancer method")
	cmd.Flags().IntVar(&keepaliveMaxCon, "keepalive-max-connections", 0, "Max keepalive connections")

	return cmd
}
