package domain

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

// DomainOptions holds the dependencies injected into domain commands.
type DomainOptions struct {
	GetClient       func() (*api.Client, error)
	GetOutputFormat func() string
	GetOrganization func() string
}

// NewCmdDomain returns the parent "domain" command with all subcommands.
func NewCmdDomain(opts *DomainOptions) *cobra.Command {
	var (
		serverID int
		siteID   int
	)

	cmd := &cobra.Command{
		Use:   "domain",
		Short: "Manage domains for a site",
		Long:  "List, inspect, create, update, delete domains and manage their certificates and nginx configuration.",
	}

	cmd.PersistentFlags().IntVar(&serverID, "server", 0, "Server ID")
	_ = cmd.MarkPersistentFlagRequired("server")
	cmd.PersistentFlags().IntVar(&siteID, "site", 0, "Site ID")
	_ = cmd.MarkPersistentFlagRequired("site")

	cmd.AddCommand(newListCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newCreateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newUpdateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newDeleteCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newActivateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newNginxGetCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newNginxUpdateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(newConfigsCmd(opts, &serverID, &siteID))

	// certificate sub-group (singular)
	certCmd := &cobra.Command{
		Use:   "certificate",
		Short: "Manage the active certificate for a domain",
	}
	certCmd.AddCommand(newCertificateGetCmd(opts, &serverID, &siteID))
	certCmd.AddCommand(newCertificateInstallCmd(opts, &serverID, &siteID))
	certCmd.AddCommand(newCertificateRemoveCmd(opts, &serverID, &siteID))
	certCmd.AddCommand(newCertificateActivateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(certCmd)

	// certificates sub-group (plural)
	certsCmd := &cobra.Command{
		Use:   "certificates",
		Short: "Manage all certificates for a domain",
	}
	certsCmd.AddCommand(newCertificatesListCmd(opts, &serverID, &siteID))
	certsCmd.AddCommand(newCertificatesGetCmd(opts, &serverID, &siteID))
	certsCmd.AddCommand(newCertificatesActiveCmd(opts, &serverID, &siteID))
	certsCmd.AddCommand(newCertificatesActivateCmd(opts, &serverID, &siteID))
	cmd.AddCommand(certsCmd)

	return cmd
}

// --------------------------------------------------------------------------
// list
// --------------------------------------------------------------------------

func newListCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all domains for the site",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains", org, *serverID, *siteID)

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

func newGetCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <domainId>",
		Short: "Get details of a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s", org, *serverID, *siteID, args[0])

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

func newCreateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	var (
		domainName string
		domainType string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new domain",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains", org, *serverID, *siteID)

			payload := map[string]interface{}{
				"domain": domainName,
				"type":   domainType,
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

	cmd.Flags().StringVar(&domainName, "domain", "", "Domain name")
	_ = cmd.MarkFlagRequired("domain")
	cmd.Flags().StringVar(&domainType, "type", "primary", "Domain type (e.g. primary, alias)")

	return cmd
}

// --------------------------------------------------------------------------
// update
// --------------------------------------------------------------------------

func newUpdateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	var domainName string

	cmd := &cobra.Command{
		Use:   "update <domainId>",
		Short: "Update a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s", org, *serverID, *siteID, args[0])

			payload := map[string]interface{}{}
			if cmd.Flags().Changed("domain") {
				payload["domain"] = domainName
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return fmt.Errorf("marshaling request body: %w", err)
			}

			body, err := client.Patch(path, bytes.NewReader(data))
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

	cmd.Flags().StringVar(&domainName, "domain", "", "Domain name")

	return cmd
}

// --------------------------------------------------------------------------
// delete
// --------------------------------------------------------------------------

func newDeleteCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	var confirm bool

	cmd := &cobra.Command{
		Use:   "delete <domainId>",
		Short: "Delete a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			domainID := args[0]

			if !confirm {
				fmt.Fprintf(os.Stderr, "Are you sure you want to delete domain %s? [y/N]: ", domainID)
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
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s", org, *serverID, *siteID, domainID))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Domain %s deleted successfully.\n", domainID)
			return nil
		},
	}

	cmd.Flags().BoolVar(&confirm, "confirm", false, "Skip confirmation prompt")

	return cmd
}

// --------------------------------------------------------------------------
// activate
// --------------------------------------------------------------------------

func newActivateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "activate <domainId>",
		Short: "Activate a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/actions", org, *serverID, *siteID, args[0])

			payload := map[string]string{"action": "activate"}
			_, err = client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Domain %s activation initiated successfully.\n", args[0])
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// nginx-get
// --------------------------------------------------------------------------

func newNginxGetCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nginx-get <domainId>",
		Short: "Get the nginx configuration for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/nginx", org, *serverID, *siteID, args[0])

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
// nginx-update
// --------------------------------------------------------------------------

func newNginxUpdateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	var content string

	cmd := &cobra.Command{
		Use:   "nginx-update <domainId>",
		Short: "Update the nginx configuration for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/nginx", org, *serverID, *siteID, args[0])

			payload := map[string]interface{}{
				"content": content,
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

	cmd.Flags().StringVar(&content, "content", "", "Nginx configuration content")
	_ = cmd.MarkFlagRequired("content")

	return cmd
}

// --------------------------------------------------------------------------
// configs
// --------------------------------------------------------------------------

func newConfigsCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "configs <domainId>",
		Short: "Get configurations for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/configurations", org, *serverID, *siteID, args[0])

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
// certificate get
// --------------------------------------------------------------------------

func newCertificateGetCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <domainId>",
		Short: "Get the certificate for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificate", org, *serverID, *siteID, args[0])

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
// certificate install
// --------------------------------------------------------------------------

func newCertificateInstallCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	var certType string
	var verificationMethod string
	var keyType string
	var preferredChain string

	cmd := &cobra.Command{
		Use:   "install <domainId>",
		Short: "Install a certificate for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			apiPath := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates", org, *serverID, *siteID, args[0])

			payload := map[string]interface{}{
				"type": certType,
			}
			if certType == "letsencrypt" {
				le := map[string]interface{}{
					"verification_method": verificationMethod,
					"key_type":            keyType,
				}
				if preferredChain != "" {
					le["preferred_chain"] = preferredChain
				}
				payload["letsencrypt"] = le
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

	cmd.Flags().StringVar(&certType, "type", "", "Certificate type (e.g. letsencrypt)")
	cmd.Flags().StringVar(&verificationMethod, "verification-method", "http-01", "Verification method for Let's Encrypt (http-01 or dns-01)")
	cmd.Flags().StringVar(&keyType, "key-type", "ecdsa", "Key type for Let's Encrypt (ecdsa or rsa)")
	cmd.Flags().StringVar(&preferredChain, "preferred-chain", "", "Preferred certificate chain (e.g. 'ISRG Root X1')")
	_ = cmd.MarkFlagRequired("type")

	return cmd
}

// --------------------------------------------------------------------------
// certificate remove
// --------------------------------------------------------------------------

func newCertificateRemoveCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <domainId> <certificateId>",
		Short: "Remove a certificate for a domain",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			_, err = client.Delete(fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates/%s", org, *serverID, *siteID, args[0], args[1]))
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Certificate %s for domain %s removed successfully.\n", args[1], args[0])
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// certificate activate
// --------------------------------------------------------------------------

func newCertificateActivateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "activate <domainId> <certificateId>",
		Short: "Activate a certificate for a domain",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates/%s/actions", org, *serverID, *siteID, args[0], args[1])

			payload := map[string]string{"action": "activate"}
			_, err = client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Certificate %s for domain %s activation initiated successfully.\n", args[1], args[0])
			return nil
		},
	}

	return cmd
}

// --------------------------------------------------------------------------
// certificates list
// --------------------------------------------------------------------------

func newCertificatesListCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <domainId>",
		Short: "List all certificates for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates", org, *serverID, *siteID, args[0])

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
// certificates get
// --------------------------------------------------------------------------

func newCertificatesGetCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <domainId> <certId>",
		Short: "Get details of a certificate",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates/%s", org, *serverID, *siteID, args[0], args[1])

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
// certificates active
// --------------------------------------------------------------------------

func newCertificatesActivateCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	return &cobra.Command{
		Use:   "activate <domainId> <certId>",
		Short: "Activate a specific certificate",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates/%s/actions", org, *serverID, *siteID, args[0], args[1])

			payload := map[string]string{"action": "activate"}
			_, err = client.DoJSON("POST", path, payload)
			if err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "Certificate %s activation initiated for domain %s.\n", args[1], args[0])
			return nil
		},
	}
}

func newCertificatesActiveCmd(opts *DomainOptions, serverID *int, siteID *int) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "active <domainId>",
		Short: "Get the active certificate for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.GetClient()
			if err != nil {
				return err
			}

			org := opts.GetOrganization()
			path := fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%s/certificates/active", org, *serverID, *siteID, args[0])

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
