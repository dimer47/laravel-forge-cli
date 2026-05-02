package team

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

// TeamOptions holds the dependencies injected into team commands.
type TeamOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdTeam returns the parent "team" command with all subcommands.
func NewCmdTeam(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "team",
		Short: "Manage teams",
		Long:  "List, inspect, create, update, and delete teams. Manage team members and invitations.",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newMemberCmd(opts))
	cmd.AddCommand(newInviteCmd(opts))
	cmd.AddCommand(newRecipeCmd(opts))
	cmd.AddCommand(newCredentialCmd(opts))
	cmd.AddCommand(newServerShareCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all teams",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams", org)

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

func newGetCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s", org, args[0])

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

func newCreateCmd(opts *TeamOptions) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a team",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams", org)

			payload := map[string]interface{}{
				"name": name,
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

	cmd.Flags().StringVar(&name, "name", "", "Team name")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *TeamOptions) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s", org, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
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

	cmd.Flags().StringVar(&name, "name", "", "Team name")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *TeamOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete team %s? [y/N]: ", teamID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s", org, teamID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Team %s deleted successfully.\n", teamID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// member (sub-group)
// --------------------------------------------------------------------------

func newMemberCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "member",
		Short: "Manage team members",
	}

	cmd.AddCommand(newMemberListCmd(opts))
	cmd.AddCommand(newMemberGetCmd(opts))
	cmd.AddCommand(newMemberUpdateCmd(opts))
	cmd.AddCommand(newMemberRemoveCmd(opts))

	return cmd
}

func newMemberListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <teamId>",
		Short: "List team members",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/members", org, args[0])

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

func newMemberGetCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <teamId> <userId>",
		Short: "Get a team member",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/members/%s", org, args[0], args[1])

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

func newMemberUpdateCmd(opts *TeamOptions) *cobra.Command {
	var roleID int

	cmd := &cobra.Command{
		Use:   "update <teamId> <userId>",
		Short: "Update a team member",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/members/%s", org, args[0], args[1])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("role-id") {
				payload["role_id"] = roleID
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

	cmd.Flags().IntVar(&roleID, "role-id", 0, "Role ID")

	return cmd
}

func newMemberRemoveCmd(opts *TeamOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "remove <teamId> <userId>",
		Short: "Remove a team member",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamID := args[0]
			userID := args[1]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to remove member %s from team %s? [y/N]: ", userID, teamID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s/members/%s", org, teamID, userID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Member %s removed from team %s successfully.\n", userID, teamID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// invite (sub-group)
// --------------------------------------------------------------------------

func newInviteCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "invite",
		Short: "Manage team invitations",
	}

	cmd.AddCommand(newInviteListCmd(opts))
	cmd.AddCommand(newInviteCreateCmd(opts))
	cmd.AddCommand(newInviteGetCmd(opts))
	cmd.AddCommand(newInviteDeleteCmd(opts))

	return cmd
}

func newInviteListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <teamId>",
		Short: "List team invitations",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/invites", org, args[0])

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

func newInviteCreateCmd(opts *TeamOptions) *cobra.Command {
	var (
		email  string
		roleID int
	)

	cmd := &cobra.Command{
		Use:   "create <teamId>",
		Short: "Create a team invitation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/invites", org, args[0])

			payload := map[string]interface{}{
				"email": email,
			}
			if cmd.Flags().Changed("role-id") {
				payload["role_id"] = roleID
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

	cmd.Flags().StringVar(&email, "email", "", "Email address to invite")
	_ = cmd.MarkFlagRequired("email")
	cmd.Flags().IntVar(&roleID, "role-id", 0, "Role ID for the invitation")

	return cmd
}

func newInviteGetCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <teamId> <inviteId>",
		Short: "Get a team invitation",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/invites/%s", org, args[0], args[1])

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

func newInviteDeleteCmd(opts *TeamOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <teamId> <inviteId>",
		Short: "Delete a team invitation",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamID := args[0]
			inviteID := args[1]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete invitation %s from team %s? [y/N]: ", inviteID, teamID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s/invites/%s", org, teamID, inviteID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Invitation %s deleted from team %s successfully.\n", inviteID, teamID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// recipe (sub-group)
// --------------------------------------------------------------------------

func newRecipeCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "Manage team recipes",
	}

	cmd.AddCommand(newRecipeListCmd(opts))
	cmd.AddCommand(newRecipeAddCmd(opts))
	cmd.AddCommand(newRecipeRemoveCmd(opts))

	return cmd
}

func newRecipeListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <teamId>",
		Short: "List team recipes",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/recipes", org, args[0])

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

func newRecipeAddCmd(opts *TeamOptions) *cobra.Command {
	var recipeID int

	cmd := &cobra.Command{
		Use:   "add <teamId>",
		Short: "Add a recipe to a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/recipes", org, args[0])

			payload := map[string]interface{}{
				"recipe_id": recipeID,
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

	cmd.Flags().IntVar(&recipeID, "recipe-id", 0, "Recipe ID (required)")
	_ = cmd.MarkFlagRequired("recipe-id")

	return cmd
}

func newRecipeRemoveCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <teamId> <recipeId>",
		Short: "Remove a recipe from a team",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s/recipes/%s", org, args[0], args[1]))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Recipe %s removed from team %s successfully.\n", args[1], args[0])
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// credential (sub-group)
// --------------------------------------------------------------------------

func newCredentialCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "credential",
		Short: "Manage team server credentials",
	}

	cmd.AddCommand(newCredentialListCmd(opts))
	cmd.AddCommand(newCredentialAddCmd(opts))
	cmd.AddCommand(newCredentialRemoveCmd(opts))

	return cmd
}

func newCredentialListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <teamId>",
		Short: "List team server credentials",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/server-credentials", org, args[0])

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

func newCredentialAddCmd(opts *TeamOptions) *cobra.Command {
	var credentialID int

	cmd := &cobra.Command{
		Use:   "add <teamId>",
		Short: "Add a server credential to a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/server-credentials", org, args[0])

			payload := map[string]interface{}{
				"credential_id": credentialID,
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

	cmd.Flags().IntVar(&credentialID, "credential-id", 0, "Server credential ID (required)")
	_ = cmd.MarkFlagRequired("credential-id")

	return cmd
}

func newCredentialRemoveCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <teamId> <credentialId>",
		Short: "Remove a server credential from a team",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s/server-credentials/%s", org, args[0], args[1]))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Credential %s removed from team %s successfully.\n", args[1], args[0])
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// server (sub-group for server sharing)
// --------------------------------------------------------------------------

func newServerShareCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Manage team servers",
	}

	cmd.AddCommand(newServerListCmd(opts))
	cmd.AddCommand(newServerAddCmd(opts))
	cmd.AddCommand(newServerRemoveCmd(opts))

	return cmd
}

func newServerListCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <teamId>",
		Short: "List team servers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/servers", org, args[0])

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

func newServerAddCmd(opts *TeamOptions) *cobra.Command {
	var serverID int

	cmd := &cobra.Command{
		Use:   "add <teamId>",
		Short: "Add a server to a team",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/teams/%s/servers", org, args[0])

			payload := map[string]interface{}{
				"server_id": serverID,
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

	cmd.Flags().IntVar(&serverID, "server-id", 0, "Server ID (required)")
	_ = cmd.MarkFlagRequired("server-id")

	return cmd
}

func newServerRemoveCmd(opts *TeamOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <teamId> <serverId>",
		Short: "Remove a server from a team",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/teams/%s/servers/%s", org, args[0], args[1]))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Server %s removed from team %s successfully.\n", args[1], args[0])
			return nil
		},
	}

	return cmd
}
