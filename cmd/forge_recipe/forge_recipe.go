package forge_recipe

import (
	"fmt"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

type ForgeRecipeOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
}

func NewCmdForgeRecipe(opts *ForgeRecipeOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "forge-recipe",
		Short: "Manage Forge global recipes",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newRunCmd(opts))

	return cmd
}

func newListCmd(opts *ForgeRecipeOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List Forge global recipes",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/forge-recipes")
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

func newGetCmd(opts *ForgeRecipeOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a Forge global recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get(fmt.Sprintf("/forge-recipes/%s", args[0]))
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

func newRunCmd(opts *ForgeRecipeOptions) *cobra.Command {
	var servers []int

	cmd := &cobra.Command{
		Use:   "run <id>",
		Short: "Run a Forge global recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.DoJSON("POST", fmt.Sprintf("/forge-recipes/%s/runs", args[0]), map[string]interface{}{
				"servers": servers,
			})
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

	cmd.Flags().IntSliceVar(&servers, "servers", nil, "Server IDs to run on (required)")
	_ = cmd.MarkFlagRequired("servers")

	return cmd
}
