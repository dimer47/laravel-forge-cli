package deploy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// DeployOptions holds the dependencies injected into deploy commands.
type DeployOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdDeploy returns the parent "deploy" command with all subcommands.
func NewCmdDeploy(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Manage Laravel Forge deployments",
		Long:  "Trigger deployments, view status, logs, and manage deployment scripts.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().Int("site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newNowCmd(opts))
	cmd.AddCommand(newStatusCmd(opts))
	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newLogCmd(opts))
	cmd.AddCommand(newScriptGetCmd(opts))
	cmd.AddCommand(newScriptUpdateCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newHookGetCmd(opts))
	cmd.AddCommand(newHookUpdateCmd(opts))
	cmd.AddCommand(newPushToDeployEnableCmd(opts))
	cmd.AddCommand(newPushToDeployDisableCmd(opts))
	cmd.AddCommand(newDeployKeyCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// now
// --------------------------------------------------------------------------

func newNowCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "now",
		Short: "Trigger a deployment now",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments", org, serverID, siteID)

			_, err = client.Post(path, nil)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Deployment triggered successfully.\n")
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// status
// --------------------------------------------------------------------------

func newStatusCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Get the current deployment status",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/status", org, serverID, siteID)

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
// list
// --------------------------------------------------------------------------

func newListCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all deployments for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments", org, serverID, siteID)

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
// log
// --------------------------------------------------------------------------

func newLogCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log <deployId>",
		Short: "Get the log of a deployment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			deployID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/%s/log", org, serverID, siteID, deployID)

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
// script-get
// --------------------------------------------------------------------------

func newScriptGetCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "script-get",
		Short: "Get the deployment script",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/script", org, serverID, siteID)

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
// script-update
// --------------------------------------------------------------------------

func newScriptUpdateCmd(opts *DeployOptions) *cobra.Command {
	var (
		content string
		file    string
	)

	cmd := &cobra.Command{
		Use:   "script-update",
		Short: "Update the deployment script",
		RunE: func(cmd *cobra.Command, args []string) error {
			var scriptContent string

			switch {
			case file != "":
				data, err := os.ReadFile(file)
				if err != nil {
					return fmt.Errorf("reading file %s: %w", file, err)
				}
				scriptContent = string(data)
			case content != "":
				scriptContent = content
			default:
				return fmt.Errorf("either --content or --file must be specified")
			}

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/script", org, serverID, siteID)

			payload := map[string]string{"content": scriptContent}
			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			_, err = client.Put(path, bytes.NewReader(data))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Deployment script updated successfully.\n")
			return nil
		},
	}

	cmd.Flags().StringVar(&content, "content", "", "Script content")
	cmd.Flags().StringVar(&file, "file", "", "Path to a file containing the script")

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <deployId>",
		Short: "Get details of a deployment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			deployID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/%s", org, serverID, siteID, deployID)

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
// hook-get
// --------------------------------------------------------------------------

func newHookGetCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook-get",
		Short: "Get the deployment hook URL",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/deploy-hook", org, serverID, siteID)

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
// hook-update
// --------------------------------------------------------------------------

func newHookUpdateCmd(opts *DeployOptions) *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "hook-update",
		Short: "Update the deployment hook URL",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/deploy-hook", org, serverID, siteID)

			payload := map[string]interface{}{
				"url": url,
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Put(apiPath, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&url, "url", "", "Deploy hook URL (required)")
	_ = cmd.MarkFlagRequired("url")

	return cmd
}

// --------------------------------------------------------------------------
// push-to-deploy-enable
// --------------------------------------------------------------------------

func newPushToDeployEnableCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push-to-deploy-enable",
		Short: "Enable push-to-deploy for the site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/push-to-deploy", org, serverID, siteID)

			_, err = client.Post(path, nil)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Push-to-deploy enabled successfully.\n")
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// push-to-deploy-disable
// --------------------------------------------------------------------------

func newPushToDeployDisableCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push-to-deploy-disable",
		Short: "Disable push-to-deploy for the site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/push-to-deploy", org, serverID, siteID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Push-to-deploy disabled successfully.\n")
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// deploy-key
// --------------------------------------------------------------------------

func newDeployKeyCmd(opts *DeployOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy-key",
		Short: "Get the deploy key for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			siteID, _ := cmd.Flags().GetInt("site")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deploy-key", org, serverID, siteID)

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
