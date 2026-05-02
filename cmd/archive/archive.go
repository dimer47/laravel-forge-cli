package archive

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

type ArchiveOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

func NewCmdArchive(opts *ArchiveOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Manage server archives",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))

	return cmd
}

func newListCmd(opts *ArchiveOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List archived servers",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			body, err := client.Get(fmt.Sprintf("/orgs/%s/servers/archives", org))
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

func newCreateCmd(opts *ArchiveOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Archive a server",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			payload := map[string]interface{}{"server_id": serverID}
			data, _ := json.Marshal(payload)

			body, err := client.Post(fmt.Sprintf("/orgs/%s/servers/archives", org), bytes.NewReader(data))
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

	cmd.Flags().IntVar(&serverID, "server-id", 0, "Server ID to archive")
	_ = cmd.MarkFlagRequired("server-id")

	return cmd
}

func newDeleteCmd(opts *ArchiveOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <serverId>",
		Short: "Remove an archived server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete archived server %s? [y/N]: ", args[0])
				var answer string
				fmt.Scanln(&answer)
				if strings.TrimSpace(strings.ToLower(answer)) != "y" {
					fmt.Fprintln(os.Stderr, "Aborted.")
					return nil
				}
			}

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/archives/%s", org, args[0]))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Archived server %s deleted successfully.\n", args[0])
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")
	return cmd
}
