package organization

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/dimer47/laravel-forge-cli/cmd/auth"
	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/config"
	"github.com/dimer47/laravel-forge-cli/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// OrganizationOptions holds the dependencies injected into organization commands.
type OrganizationOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdOrganization returns the parent "organization" command with all subcommands.
func NewCmdOrganization(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Manage organization",
		Long:  "View organization details, server credentials, and VPCs.",
	}

	cmd.AddCommand(newListOrgsCmd(opts))
	cmd.AddCommand(newShowCmd(opts))
	cmd.AddCommand(newSwitchOrgCmd(opts))
	cmd.AddCommand(newCredentialCmd(opts))
	cmd.AddCommand(newVpcCmd(opts))
	cmd.AddCommand(newOrgSiteListCmd(opts))
	cmd.AddCommand(newOrgSiteGetCmd(opts))

	return cmd
}

// --------------------------------------------------------------------------
// list (GET /orgs)
// --------------------------------------------------------------------------

func newListOrgsCmd(opts *OrganizationOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all organizations",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			body, err := client.Get("/orgs")
			if err != nil {
				return err
			}

			format := opts.GetOutputFormat()

			data, err := api.ExtractData(body)
			if err != nil {
				return fmt.Errorf("parsing response: %w", err)
			}

			columns := []string{"id", "name", "slug", "on_trial", "created_at"}
			return output.Print(format, data, columns)
		},
	}
}

// --------------------------------------------------------------------------
// switch (interactive org selection)
// --------------------------------------------------------------------------

func newSwitchOrgCmd(opts *OrganizationOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "switch",
		Short: "Change l'organization active",
		Long:  "Récupère les organizations depuis l'API et permet de choisir celle à utiliser par défaut.",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			orgs, err := auth.FetchOrganizations(client)
			if err != nil {
				return fmt.Errorf("impossible de récupérer les organizations : %w", err)
			}

			if len(orgs) == 0 {
				return fmt.Errorf("aucune organization trouvée")
			}

			currentOrg := opts.GetOrganization()

			chosen, err := auth.SelectOrganization(orgs, currentOrg)
			if err != nil {
				return err
			}

			// Mettre à jour la config
			cfgPath := viper.GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("impossible de charger la configuration : %w", err)
			}

			contextName := viper.GetString("context")
			ctx, resolvedName, err := config.GetActiveContext(cfg, contextName)
			if err != nil {
				return fmt.Errorf("impossible de résoudre le contexte actif : %w", err)
			}

			ctx.Organization = chosen
			cfg.Contexts[resolvedName] = *ctx

			if err := cfg.Save(cfgPath); err != nil {
				return fmt.Errorf("erreur lors de la sauvegarde : %w", err)
			}

			fmt.Printf("Organization active : %s\n", chosen)
			return nil
		},
	}
}

// --------------------------------------------------------------------------
// show
// --------------------------------------------------------------------------

func newShowCmd(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show organization details",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s", org)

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
// credential (sub-group)
// --------------------------------------------------------------------------

func newCredentialCmd(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "credential",
		Short: "Manage server credentials",
	}

	cmd.AddCommand(newCredentialListCmd(opts))
	cmd.AddCommand(newCredentialGetCmd(opts))

	return cmd
}

func newCredentialListCmd(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all server credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/server-credentials", org)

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

func newCredentialGetCmd(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get a server credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/server-credentials/%s", org, args[0])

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
// vpc (sub-group)
// --------------------------------------------------------------------------

func newVpcCmd(opts *OrganizationOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vpc",
		Short: "Manage VPCs",
	}

	cmd.AddCommand(newVpcListCmd(opts))
	cmd.AddCommand(newVpcGetCmd(opts))
	cmd.AddCommand(newVpcCreateCmd(opts))

	return cmd
}

func newVpcListCmd(opts *OrganizationOptions) *cobra.Command {
	var (
		credentialID int
		region       string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List VPCs for a credential and region",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/server-credentials/%d/regions/%s/vpcs", org, credentialID, region)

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

	cmd.Flags().IntVar(&credentialID, "credential", 0, "Credential ID")
	_ = cmd.MarkFlagRequired("credential")
	cmd.Flags().StringVar(&region, "region", "", "Region name")
	_ = cmd.MarkFlagRequired("region")

	return cmd
}

func newVpcGetCmd(opts *OrganizationOptions) *cobra.Command {
	var (
		credentialID int
		region       string
	)

	cmd := &cobra.Command{
		Use:   "get <vpcId>",
		Short: "Get a VPC",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/server-credentials/%d/regions/%s/vpcs/%s", org, credentialID, region, args[0])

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

	cmd.Flags().IntVar(&credentialID, "credential", 0, "Credential ID")
	_ = cmd.MarkFlagRequired("credential")
	cmd.Flags().StringVar(&region, "region", "", "Region name")
	_ = cmd.MarkFlagRequired("region")

	return cmd
}

func newVpcCreateCmd(opts *OrganizationOptions) *cobra.Command {
	var (
		credentialID int
		region       string
		name         string
		cidr         string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a VPC",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/server-credentials/%d/regions/%s/vpcs", org, credentialID, region)

			payload := map[string]interface{}{
				"name": name,
				"cidr": cidr,
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Post(apiPath, bytes.NewReader(data))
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

	cmd.Flags().IntVar(&credentialID, "credential", 0, "Credential ID")
	_ = cmd.MarkFlagRequired("credential")
	cmd.Flags().StringVar(&region, "region", "", "Region name")
	_ = cmd.MarkFlagRequired("region")
	cmd.Flags().StringVar(&name, "name", "", "VPC name")
	_ = cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&cidr, "cidr", "", "CIDR block")
	_ = cmd.MarkFlagRequired("cidr")

	return cmd
}

// --------------------------------------------------------------------------
// org site list (GET /orgs/{org}/sites)
// --------------------------------------------------------------------------

func newOrgSiteListCmd(opts *OrganizationOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "site-list",
		Short: "List all sites in the organization",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			body, err := client.Get(fmt.Sprintf("/orgs/%s/sites", org))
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

// --------------------------------------------------------------------------
// org site get (GET /orgs/{org}/sites/{site})
// --------------------------------------------------------------------------

func newOrgSiteGetCmd(opts *OrganizationOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "site-get <siteId>",
		Short: "Get a site in the organization",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			body, err := client.Get(fmt.Sprintf("/orgs/%s/sites/%s", org, args[0]))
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
