package permission

import (
	"fmt"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

type PermissionOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
}

func NewCmdPermission(opts *PermissionOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "permission",
		Short: "Manage permissions and predefined roles",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newPredefinedListCmd(opts))
	cmd.AddCommand(newPredefinedGetCmd(opts))

	return cmd
}

func newListCmd(opts *PermissionOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all permissions",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/permissions")
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			return output.Print(opts.GetOutputFormat(), data, nil)
		},
	}
}

func newGetCmd(opts *PermissionOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a permission",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get(fmt.Sprintf("/permissions/%s", args[0]))
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			return output.Print(opts.GetOutputFormat(), data, nil)
		},
	}
}

func newPredefinedListCmd(opts *PermissionOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "predefined-list",
		Short: "List predefined roles",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/predefined-roles")
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			return output.Print(opts.GetOutputFormat(), data, nil)
		},
	}
}

func newPredefinedGetCmd(opts *PermissionOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "predefined-get <id>",
		Short: "Get a predefined role",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get(fmt.Sprintf("/predefined-roles/%s", args[0]))
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			return output.Print(opts.GetOutputFormat(), data, nil)
		},
	}
}
