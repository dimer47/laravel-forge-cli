package recipe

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

// RecipeOptions holds the dependencies injected into recipe commands.
type RecipeOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdRecipe returns the parent "recipe" command with all subcommands.
func NewCmdRecipe(opts *RecipeOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "Manage recipes",
		Long:  "List, inspect, create, update, delete, and run recipes at the organization level.",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newGetCmd(opts))
	cmd.AddCommand(newCreateCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))
	cmd.AddCommand(newRunCmd(opts))
	cmd.AddCommand(newRunLogCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *RecipeOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all recipes",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes", org)

			body, err := client.Get(path)
			if err != nil {
				return err
			}

			data, err := api.ExtractData(body)
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()
			columns := []string{"id", "name", "user", "created_at"}
			return output.Print(format, data, columns)
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// get
// --------------------------------------------------------------------------

func newGetCmd(opts *RecipeOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <recipeId>",
		Short: "Get details of a recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			recipeID := args[0]
			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes/%s", org, recipeID)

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

func newCreateCmd(opts *RecipeOptions) *cobra.Command {
	var (
		name   string
		user   string
		script string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new recipe",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes", org)

			payload := map[string]interface{}{
				"name":   name,
				"user":   user,
				"script": script,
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

	cmd.Flags().StringVar(&name, "name", "", "Name of the recipe (required)")
	cmd.Flags().StringVar(&user, "user", "root", "User to run the recipe as")
	cmd.Flags().StringVar(&script, "script", "", "Script content (required)")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("script")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *RecipeOptions) *cobra.Command {
	var (
		name   string
		user   string
		script string
	)

	cmd := &cobra.Command{
		Use:   "update <recipeId>",
		Short: "Update an existing recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			recipeID := args[0]

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes/%s", org, recipeID)

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("name") {
				payload["name"] = name
			}
			if cmd.Flags().Changed("user") {
				payload["user"] = user
			}
			if cmd.Flags().Changed("script") {
				payload["script"] = script
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			respBody, err := client.Put(path, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&name, "name", "", "Name of the recipe")
	cmd.Flags().StringVar(&user, "user", "", "User to run the recipe as")
	cmd.Flags().StringVar(&script, "script", "", "Script content")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *RecipeOptions) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <recipeId>",
		Short: "Delete a recipe",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			recipeID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete recipe %s? [y/N]: ", recipeID)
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
			path := fmt.Sprintf("/orgs/%s/recipes/%s", org, recipeID)

			_, err = client.Delete(path)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Recipe %s deleted successfully.\n", recipeID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// run
// --------------------------------------------------------------------------

func newRunCmd(opts *RecipeOptions) *cobra.Command {
	var servers []int

	cmd := &cobra.Command{
		Use:   "run <recipeId>",
		Short: "Run a recipe on one or more servers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			recipeID := args[0]

			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes/%s/runs", org, recipeID)

			payload := map[string]interface{}{
				"servers": servers,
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

	cmd.Flags().IntSliceVar(&servers, "servers", nil, "Server IDs to run the recipe on (required)")
	_ = cmd.MarkFlagRequired("servers")

	return cmd
}

// --------------------------------------------------------------------------
// run-log
// --------------------------------------------------------------------------

func newRunLogCmd(opts *RecipeOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "run-log <recipeId> <logId>",
		Short: "Get a recipe run log",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/recipes/%s/runs/%s", org, args[0], args[1])

			body, err := client.Get(path)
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
