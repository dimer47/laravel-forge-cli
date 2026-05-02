package user

import (
	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// UserOptions holds the dependencies injected into user commands.
type UserOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
}

// NewCmdUser returns the parent "user" command with all subcommands.
func NewCmdUser(opts *UserOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage user information",
		Long:  "View current user and account details.",
	}

	cmd.AddCommand(newMeCmd(opts))
	cmd.AddCommand(newShowCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// me
// --------------------------------------------------------------------------

func newMeCmd(opts *UserOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "me",
		Short: "Get the authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/me")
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
// show
// --------------------------------------------------------------------------

func newShowCmd(opts *UserOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Get user account details",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/user")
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
