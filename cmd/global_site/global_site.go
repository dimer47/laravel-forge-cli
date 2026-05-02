package global_site

import (
	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

type GlobalSiteOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
}

func NewCmdGlobalSite(opts *GlobalSiteOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "sites",
		Short: "List all sites across all organizations",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/sites")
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
