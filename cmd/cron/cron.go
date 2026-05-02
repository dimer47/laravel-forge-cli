package cron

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

// CronOptions holds the dependencies injected into cron commands.
type CronOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdCron returns the parent "cron" command with all subcommands.
func NewCmdCron(opts *CronOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cron",
		Short: "Manage scheduled jobs on a server",
		Long:  "List, inspect, create, delete, and view output of scheduled jobs on a server.",
	}

	cmd.PersistentFlags().IntP("server", "s", 0, "Server ID (required)")
	_ = cmd.MarkPersistentFlagRequired("server")

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newOutputCmd(opts))
	cmd.AddCommand(newSiteListCmd(opts))
	cmd.AddCommand(newSiteGetCmd(opts))
	cmd.AddCommand(newSiteCreateCmd(opts))
	cmd.AddCommand(newSiteDeleteCmd(opts))
	cmd.AddCommand(newSiteOutputCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *CronOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all scheduled jobs on a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs", org, serverID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "command", "frequency", "user", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *CronOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <jobId>",
		Short: "Get details of a scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			jobID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs/%s", org, serverID, jobID)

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

func newCreateCmd(opts *CronOptions) *cobra.Command {
	var (
		command   string
		frequency string
		user      string
		cron      string
		siteID    int
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new scheduled job",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs", org, serverID)

			payload := map[string]interface{}{
				"command":   command,
				"frequency": frequency,
				"user":      user,
			}
			if cron != "" {
				payload["cron"] = cron
			}
			if siteID > 0 {
				payload["site_id"] = siteID
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Post(path, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&command, "command", "", "Command to execute (required)")
	cmd.Flags().StringVar(&frequency, "frequency", "", "Frequency: hourly, daily, custom, etc. (required)")
	cmd.Flags().StringVar(&user, "user", "forge", "User to run the job as")
	cmd.Flags().StringVar(&cron, "cron", "", "Cron expression (for frequency=custom)")
	cmd.Flags().IntVar(&siteID, "site-id", 0, "Site ID to associate the job with (optional)")
	_ = cmd.MarkFlagRequired("command")
	_ = cmd.MarkFlagRequired("frequency")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *CronOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <jobId>",
		Short: "Delete a scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			jobID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete scheduled job %s? [y/N]: ", jobID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs/%s", org, serverID, jobID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Scheduled job %s deleted successfully.\n", jobID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// output
// --------------------------------------------------------------------------

func newOutputCmd(opts *CronOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "output <jobId>",
		Short: "Get the output of a scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			jobID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs/%s/output", org, serverID, jobID)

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
// site-list
// --------------------------------------------------------------------------

func newSiteListCmd(opts *CronOptions) *cobra.Command {
	var siteID int

	cmd := &cobra.Command{
		Use:   "site-list",
		Short: "List all scheduled jobs for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs", org, serverID, siteID)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "command", "frequency", "user", "status", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	cmd.Flags().IntVar(&siteID, "site", 0, "Site ID (required)")
	_ = cmd.MarkFlagRequired("site")

	return cmd
}

// --------------------------------------------------------------------------
// site-get
// --------------------------------------------------------------------------

func newSiteGetCmd(opts *CronOptions) *cobra.Command {
	var siteID int

	cmd := &cobra.Command{
		Use:   "site-get <jobId>",
		Short: "Get details of a site-level scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			jobID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%s", org, serverID, siteID, jobID)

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

	cmd.Flags().IntVar(&siteID, "site", 0, "Site ID (required)")
	_ = cmd.MarkFlagRequired("site")

	return cmd
}

// --------------------------------------------------------------------------
// site-create
// --------------------------------------------------------------------------

func newSiteCreateCmd(opts *CronOptions) *cobra.Command {
	var (
		siteID    int
		command   string
		frequency string
		user      string
		cronExpr  string
	)

	cmd := &cobra.Command{
		Use:   "site-create",
		Short: "Create a new scheduled job for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs", org, serverID, siteID)

			payload := map[string]interface{}{
				"command":   command,
				"frequency": frequency,
				"user":      user,
			}
			if cronExpr != "" {
				payload["cron"] = cronExpr
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Post(path, bytes.NewReader(data))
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

	cmd.Flags().IntVar(&siteID, "site", 0, "Site ID (required)")
	_ = cmd.MarkFlagRequired("site")
	cmd.Flags().StringVar(&command, "command", "", "Command to execute (required)")
	cmd.Flags().StringVar(&frequency, "frequency", "", "Frequency: hourly, daily, custom, etc. (required)")
	cmd.Flags().StringVar(&user, "user", "forge", "User to run the job as")
	cmd.Flags().StringVar(&cronExpr, "cron", "", "Cron expression (for frequency=custom)")
	_ = cmd.MarkFlagRequired("command")
	_ = cmd.MarkFlagRequired("frequency")

	return cmd
}

// --------------------------------------------------------------------------
// site-delete
// --------------------------------------------------------------------------

func newSiteDeleteCmd(opts *CronOptions) *cobra.Command {
	var (
		siteID  int
		confirm bool
	)

	cmd := &cobra.Command{
		Use:   "site-delete <jobId>",
		Short: "Delete a site-level scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			jobID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete scheduled job %s? [y/N]: ", jobID)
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
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%s", org, serverID, siteID, jobID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Scheduled job %s deleted successfully.\n", jobID)
			return nil
		},
	}

	cmd.Flags().IntVar(&siteID, "site", 0, "Site ID (required)")
	_ = cmd.MarkFlagRequired("site")
	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// site-output
// --------------------------------------------------------------------------

func newSiteOutputCmd(opts *CronOptions) *cobra.Command {
	var siteID int

	cmd := &cobra.Command{
		Use:   "site-output <jobId>",
		Short: "Get the output of a site-level scheduled job",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			jobID := args[0]
			serverID, _ := cmd.Flags().GetInt("server")
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%s/output", org, serverID, siteID, jobID)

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

	cmd.Flags().IntVar(&siteID, "site", 0, "Site ID (required)")
	_ = cmd.MarkFlagRequired("site")

	return cmd
}
