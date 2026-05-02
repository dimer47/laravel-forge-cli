package provider

import (
	"fmt"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// ProviderOptions holds the dependencies injected into provider commands.
type ProviderOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
}

// NewCmdProvider returns the parent "provider" command with all subcommands.
func NewCmdProvider(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "Manage server providers",
		Long:  "List providers, regions, and sizes.",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newRegionsCmd(opts))
	cmd.AddCommand(newRegionCmd(opts))
	cmd.AddCommand(newSizesCmd(opts))
	cmd.AddCommand(newSizeCmd(opts))
	cmd.AddCommand(newRegionSizesCmd(opts))
	cmd.AddCommand(newRegionSizeCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/providers")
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

func newGetCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s", args[0])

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
// regions
// --------------------------------------------------------------------------

func newRegionsCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "regions <providerId>",
		Short: "List regions for a provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s/regions", args[0])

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
// region
// --------------------------------------------------------------------------

func newRegionCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "region <providerId> <regionId>",
		Short: "Get a specific region for a provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s/regions/%s", args[0], args[1])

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
// sizes
// --------------------------------------------------------------------------

func newSizesCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sizes <providerId>",
		Short: "List sizes for a provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s/sizes", args[0])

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
// size
// --------------------------------------------------------------------------

func newSizeCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "size <providerId> <sizeId>",
		Short: "Get a specific size for a provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s/sizes/%s", args[0], args[1])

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
// region-sizes
// --------------------------------------------------------------------------

func newRegionSizesCmd(opts *ProviderOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "region-sizes <providerId> <regionId>",
		Short: "List sizes available in a specific region",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/providers/%s/regions/%s/sizes", args[0], args[1])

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

func newRegionSizeCmd(opts *ProviderOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "region-size <providerId> <regionId> <sizeId>",
		Short: "Get a specific size in a specific region",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get(fmt.Sprintf("/providers/%s/regions/%s/sizes/%s", args[0], args[1], args[2]))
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
