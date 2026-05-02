package nginx_template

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

// NginxTemplateOptions holds the dependencies injected into nginx template commands.
type NginxTemplateOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdNginxTemplate returns the parent "nginx-template" command with all subcommands.
func NewCmdNginxTemplate(opts *NginxTemplateOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "nginx-template",
		Short: "Manage Nginx templates",
		Long:  "List, inspect, create, update, and delete Nginx templates on a server.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts, &serverID))
	cmd.AddCommand(newGetCmd(opts, &serverID))
	cmd.AddCommand(newCreateCmd(opts, &serverID))
	cmd.AddCommand(newUpdateCmd(opts, &serverID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *NginxTemplateOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all Nginx templates",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates", org, *serverID)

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
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *NginxTemplateOptions, serverID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get an Nginx template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%s", org, *serverID, args[0])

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

func newCreateCmd(opts *NginxTemplateOptions, serverID *int) *cobra.Command {
	var (
		name    string
		content string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an Nginx template",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates", org, *serverID)

			payload := map[string]interface{}{
				"name":    name,
				"content": content,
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

	cmd.Flags().StringVar(&name, "name", "", "Template name")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&content, "content", "", "Template content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *NginxTemplateOptions, serverID *int) *cobra.Command {
	var (
		name    string
		content string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an Nginx template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%s", org, *serverID, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
			}
			if cmd.Flags().Changed("content") {
				payload["content"] = content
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

	cmd.Flags().StringVar(&name, "name", "", "Template name")
	cmd.Flags().StringVar(&content, "content", "", "Template content")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *NginxTemplateOptions, serverID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an Nginx template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			templateID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete Nginx template %s? [y/N]: ", templateID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%s", org, *serverID, templateID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Nginx template %s deleted successfully.\n", templateID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}
