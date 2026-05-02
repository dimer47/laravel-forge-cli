package service

import (
	"fmt"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
)

// ServiceOptions holds the dependencies injected into service commands.
type ServiceOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdService returns the parent "service" command with all subcommands.
func NewCmdService(opts *ServiceOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "service",
		Short: "Manage server services (nginx, mysql, php, postgres, redis, supervisor)",
		Long:  "Perform actions (restart, stop, start, etc.) on server services.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newServiceActionCmd(opts, "nginx", "nginx"))
	cmd.AddCommand(newServiceActionCmd(opts, "mysql", "mysql"))
	cmd.AddCommand(newServiceActionCmd(opts, "php", "php"))
	cmd.AddCommand(newServiceActionCmd(opts, "postgres", "postgres"))
	cmd.AddCommand(newServiceActionCmd(opts, "redis", "redis"))
	cmd.AddCommand(newServiceActionCmd(opts, "supervisor", "supervisor"))

	return cmd
}

// newServiceActionCmd creates a command that sends an action to a specific service.
func newServiceActionCmd(opts *ServiceOptions, serviceName, urlSegment string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("%s <action>", serviceName),
		Short: fmt.Sprintf("Perform an action on the %s service (restart, stop, start, ...)", serviceName),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			action := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/services/%s/actions", org, serverID, urlSegment)

			payload := map[string]string{"action": action}
			body, err := client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				// Some action endpoints may return empty or non-data responses.
				fmt.Fprintf(cmd.ErrOrStderr(), "Action '%s' on %s initiated successfully.\n", action, serviceName)
				return nil
			}

			format := opts.GetOutputFormat()
			return output.Print(format, data, nil)
		},
	}

	return cmd
}
