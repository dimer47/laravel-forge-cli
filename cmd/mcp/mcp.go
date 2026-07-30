package mcp_cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/config"
	"github.com/dimer47/laravel-forge-cli/internal/keychain"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewCmdMcpServe returns the mcp-serve command.
func NewCmdMcpServe() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp-serve",
		Short: "Lance un serveur MCP (Model Context Protocol) via stdio",
		Long: `Demarre un serveur MCP qui expose les commandes forge-cli comme outils
pour les assistants IA (Claude Code, VS Code, JetBrains, etc.).

Le serveur communique via stdin/stdout en JSON-RPC.

Configuration dans les settings Claude Code :
  {
    "mcpServers": {
      "forge": {
        "command": "forge-cli",
        "args": ["mcp-serve"],
        "env": {
          "FORGE_API_TOKEN": "your-forge-api-token"
        }
      }
    }
  }`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMcpServer()
		},
		SilenceUsage: true,
	}
}

func runMcpServer() error {
	s := server.NewMCPServer(
		"forge-cli",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	// =====================================================================
	// Servers
	// =====================================================================

	s.AddTool(mcp.NewTool("server-list",
		mcp.WithDescription("Liste tous les serveurs de l'organisation Laravel Forge."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation (defaut: depuis la config)")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/servers", org), nil
	}))

	s.AddTool(mcp.NewTool("server-get",
		mcp.WithDescription("Obtient les details complets d'un serveur Forge par son ID."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("server-create",
		mcp.WithDescription("Cree un nouveau serveur dans l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom du serveur")),
		mcp.WithString("provider", mcp.Required(), mcp.Description("Fournisseur cloud (ocean2, linode, aws, etc.)")),
		mcp.WithNumber("credential", mcp.Required(), mcp.Description("ID du credential du provider")),
		mcp.WithString("type", mcp.Description("Type de serveur (app, web, loadbalancer, cache, database, worker)")),
		mcp.WithString("region", mcp.Required(), mcp.Description("Region du serveur")),
		mcp.WithString("size", mcp.Required(), mcp.Description("Taille du serveur")),
		mcp.WithString("phpVersion", mcp.Description("Version PHP (ex: php83)")),
		mcp.WithString("database", mcp.Description("Type de base de donnees (mysql8, mariadb, postgres16)")),
		mcp.WithString("databaseName", mcp.Description("Nom de la base de donnees a creer")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		body := map[string]interface{}{
			"name":       r.GetString("name", ""),
			"provider":   r.GetString("provider", ""),
			"credential": getIntParam(r, "credential", 0),
			"region":     r.GetString("region", ""),
			"size":       r.GetString("size", ""),
		}
		if v := getParam(r, "type", ""); v != "" {
			body["type"] = v
		}
		if v := getParam(r, "phpVersion", ""); v != "" {
			body["php_version"] = v
		}
		if v := getParam(r, "database", ""); v != "" {
			body["database"] = v
		}
		if v := getParam(r, "databaseName", ""); v != "" {
			body["database_name"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers", org), body
	}))

	s.AddTool(mcp.NewTool("server-delete",
		mcp.WithDescription("Supprime un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("server-reboot",
		mcp.WithDescription("Redemarrer un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/actions", org, serverId),
			map[string]interface{}{"action": "reboot"}
	}))

	s.AddTool(mcp.NewTool("server-events",
		mcp.WithDescription("Liste les evenements recents d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/events", org, serverId), nil
	}))

	// =====================================================================
	// Sites
	// =====================================================================

	s.AddTool(mcp.NewTool("site-list",
		mcp.WithDescription("Liste tous les sites d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("site-get",
		mcp.WithDescription("Obtient les details d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		client, err := resolveClient()
		if err != nil {
			return errorResult(err), nil
		}

		org := getParam(request, "organization", resolveOrganization())
		serverId := getIntParam(request, "serverId", 0)
		siteId := getIntParam(request, "siteId", 0)

		// L'API Forge ne supporte pas GET /sites/{id}, on liste puis on filtre
		path := fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverId)
		data, err := client.Get(path)
		if err != nil {
			return errorResult(err), nil
		}

		// Parse la reponse JSON:API
		var response map[string]interface{}
		if err := json.Unmarshal(data, &response); err != nil {
			return errorResult(fmt.Errorf("impossible de parser la reponse: %v", err)), nil
		}

		sites, ok := response["data"].([]interface{})
		if !ok {
			return errorResult(fmt.Errorf("format de reponse inattendu: champ 'data' absent ou invalide")), nil
		}

		for _, s := range sites {
			site, ok := s.(map[string]interface{})
			if !ok {
				continue
			}
			// L'ID peut etre un string ou un float64
			siteIdStr := strconv.Itoa(siteId)
			switch id := site["id"].(type) {
			case string:
				if id == siteIdStr {
					formatted, _ := json.MarshalIndent(site, "", "  ")
					return textResult(string(formatted)), nil
				}
			case float64:
				if int(id) == siteId {
					formatted, _ := json.MarshalIndent(site, "", "  ")
					return textResult(string(formatted)), nil
				}
			}
		}

		return errorResult(fmt.Errorf("site avec l'ID %d introuvable sur le serveur %d", siteId, serverId)), nil
	})

	s.AddTool(mcp.NewTool("site-create",
		mcp.WithDescription("Cree un nouveau site sur un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("domain", mcp.Required(), mcp.Description("Nom de domaine du site")),
		mcp.WithString("projectType", mcp.Description("Type de projet (php, html, symfony, symfony_dev, symfony_four)")),
		mcp.WithString("phpVersion", mcp.Description("Version PHP (ex: php83)")),
		mcp.WithString("directory", mcp.Description("Repertoire du projet")),
		mcp.WithString("webDirectory", mcp.Description("Repertoire web (defaut: /public)")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"domain": r.GetString("domain", ""),
		}
		if v := getParam(r, "projectType", ""); v != "" {
			body["project_type"] = v
		}
		if v := getParam(r, "phpVersion", ""); v != "" {
			body["php_version"] = v
		}
		if v := getParam(r, "directory", ""); v != "" {
			body["directory"] = v
		}
		if v := getParam(r, "webDirectory", ""); v != "" {
			body["web_directory"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("site-update",
		mcp.WithDescription("Met a jour un site existant."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("domain", mcp.Description("Nom de domaine")),
		mcp.WithString("directory", mcp.Description("Repertoire du projet")),
		mcp.WithString("webDirectory", mcp.Description("Repertoire web")),
		mcp.WithString("phpVersion", mcp.Description("Version PHP")),
	), makeHandler("PUT", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		body := map[string]interface{}{}
		if v := getParam(r, "domain", ""); v != "" {
			body["domain"] = v
		}
		if v := getParam(r, "directory", ""); v != "" {
			body["directory"] = v
		}
		if v := getParam(r, "webDirectory", ""); v != "" {
			body["web_directory"] = v
		}
		if v := getParam(r, "phpVersion", ""); v != "" {
			body["php_version"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d", org, serverId, siteId), body
	}))

	s.AddTool(mcp.NewTool("site-delete",
		mcp.WithDescription("Supprime un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d", org, serverId, siteId), nil
	}))

	// =====================================================================
	// Domains
	// =====================================================================

	s.AddTool(mcp.NewTool("domain-list",
		mcp.WithDescription("Liste les domaines d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("domain-get",
		mcp.WithDescription("Obtient les details d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d", org, serverId, siteId, domainId), nil
	}))

	s.AddTool(mcp.NewTool("domain-create",
		mcp.WithDescription("Cree un nouveau domaine sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("domain", mcp.Required(), mcp.Description("Nom de domaine")),
		mcp.WithString("type", mcp.Description("Type de domaine")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		body := map[string]interface{}{
			"domain": r.GetString("domain", ""),
		}
		if v := getParam(r, "type", ""); v != "" {
			body["type"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains", org, serverId, siteId), body
	}))

	s.AddTool(mcp.NewTool("domain-delete",
		mcp.WithDescription("Supprime un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d", org, serverId, siteId, domainId), nil
	}))

	s.AddTool(mcp.NewTool("domain-activate",
		mcp.WithDescription("Active un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/actions", org, serverId, siteId, domainId),
			map[string]interface{}{"action": "activate"}
	}))

	// =====================================================================
	// Certificates
	// =====================================================================

	s.AddTool(mcp.NewTool("certificate-get",
		mcp.WithDescription("Obtient le certificat d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificate", org, serverId, siteId, domainId), nil
	}))

	s.AddTool(mcp.NewTool("certificate-install",
		mcp.WithDescription("Installe un certificat sur un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
		mcp.WithString("type", mcp.Description("Type de certificat (defaut: letsencrypt)")),
		mcp.WithString("verificationMethod", mcp.Description("Methode de verification Let's Encrypt: http-01 ou dns-01 (defaut: http-01)")),
		mcp.WithString("keyType", mcp.Description("Type de cle: ecdsa ou rsa (defaut: ecdsa)")),
		mcp.WithString("preferredChain", mcp.Description("Chaine de certificat preferee (ex: 'ISRG Root X1')")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		certType := getParam(r, "type", "letsencrypt")
		payload := map[string]interface{}{"type": certType}
		if certType == "letsencrypt" {
			le := map[string]interface{}{
				"verification_method": getParam(r, "verificationMethod", "http-01"),
				"key_type":            getParam(r, "keyType", "ecdsa"),
			}
			if v := getParam(r, "preferredChain", ""); v != "" {
				le["preferred_chain"] = v
			}
			payload["letsencrypt"] = le
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates", org, serverId, siteId, domainId), payload
	}))

	s.AddTool(mcp.NewTool("certificate-remove",
		mcp.WithDescription("Supprime un certificat d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
		mcp.WithNumber("certificateId", mcp.Required(), mcp.Description("ID du certificat")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		certificateId := getIntParam(r, "certificateId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates/%d", org, serverId, siteId, domainId, certificateId), nil
	}))

	s.AddTool(mcp.NewTool("certificate-activate",
		mcp.WithDescription("Active un certificat d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
		mcp.WithNumber("certificateId", mcp.Required(), mcp.Description("ID du certificat")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		certificateId := getIntParam(r, "certificateId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates/%d/actions", org, serverId, siteId, domainId, certificateId),
			map[string]interface{}{"action": "activate"}
	}))

	s.AddTool(mcp.NewTool("certificates-list",
		mcp.WithDescription("Liste tous les certificats d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates", org, serverId, siteId, domainId), nil
	}))

	s.AddTool(mcp.NewTool("certificates-get",
		mcp.WithDescription("Obtient les details d'un certificat specifique."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
		mcp.WithNumber("certificateId", mcp.Required(), mcp.Description("ID du certificat")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		certificateId := getIntParam(r, "certificateId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates/%d", org, serverId, siteId, domainId, certificateId), nil
	}))

	s.AddTool(mcp.NewTool("certificates-active",
		mcp.WithDescription("Obtient le certificat actif d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/certificates/active", org, serverId, siteId, domainId), nil
	}))

	// =====================================================================
	// Nginx par domaine
	// =====================================================================

	s.AddTool(mcp.NewTool("domain-nginx-get",
		mcp.WithDescription("Recupere la configuration Nginx d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/nginx", org, serverId, siteId, domainId), nil
	}))

	s.AddTool(mcp.NewTool("domain-nginx-update",
		mcp.WithDescription("Met a jour la configuration Nginx d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
		mcp.WithString("content", mcp.Required(), mcp.Description("Contenu de la configuration Nginx")),
	), makeHandler("PUT", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/nginx", org, serverId, siteId, domainId),
			map[string]interface{}{"content": getParam(r, "content", "")}
	}))

	// =====================================================================
	// Config domaine
	// =====================================================================

	s.AddTool(mcp.NewTool("domain-configs",
		mcp.WithDescription("Recupere les configurations d'un domaine."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("domainId", mcp.Required(), mcp.Description("ID du domaine")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		domainId := getIntParam(r, "domainId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/domains/%d/configurations", org, serverId, siteId, domainId), nil
	}))

	// =====================================================================
	// Deployments
	// =====================================================================

	s.AddTool(mcp.NewTool("deploy-now",
		mcp.WithDescription("Declenche un deploiement immediatement sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("deploy-status",
		mcp.WithDescription("Obtient le statut du deploiement en cours d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/status", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("deploy-list",
		mcp.WithDescription("Liste l'historique des deploiements d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("deploy-log",
		mcp.WithDescription("Recupere le log d'un deploiement specifique."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("deploymentId", mcp.Required(), mcp.Description("ID du deploiement")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		deploymentId := getIntParam(r, "deploymentId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/%d/log", org, serverId, siteId, deploymentId), nil
	}))

	s.AddTool(mcp.NewTool("deploy-script-get",
		mcp.WithDescription("Recupere le script de deploiement d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/script", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("deploy-script-update",
		mcp.WithDescription("Met a jour le script de deploiement d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("content", mcp.Required(), mcp.Description("Contenu du script de deploiement")),
	), makeHandler("PUT", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/deployments/script", org, serverId, siteId),
			map[string]interface{}{"content": r.GetString("content", "")}
	}))

	// =====================================================================
	// Daemons (Background Processes)
	// =====================================================================

	s.AddTool(mcp.NewTool("daemon-list",
		mcp.WithDescription("Liste les processus en arriere-plan d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("daemon-get",
		mcp.WithDescription("Obtient les details d'un processus en arriere-plan."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("daemonId", mcp.Required(), mcp.Description("ID du daemon")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		daemonId := getIntParam(r, "daemonId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%d", org, serverId, daemonId), nil
	}))

	s.AddTool(mcp.NewTool("daemon-create",
		mcp.WithDescription("Cree un nouveau processus en arriere-plan sur un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom du daemon")),
		mcp.WithString("command", mcp.Required(), mcp.Description("Commande a executer")),
		mcp.WithString("user", mcp.Description("Utilisateur systeme (defaut: forge)")),
		mcp.WithNumber("siteId", mcp.Description("ID du site associe")),
		mcp.WithString("directory", mcp.Description("Repertoire de travail")),
		mcp.WithNumber("processes", mcp.Description("Nombre de processus")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"name":    r.GetString("name", ""),
			"command": r.GetString("command", ""),
		}
		if v := getParam(r, "user", ""); v != "" {
			body["user"] = v
		}
		if v := getIntParam(r, "siteId", 0); v != 0 {
			body["site_id"] = v
		}
		if v := getParam(r, "directory", ""); v != "" {
			body["directory"] = v
		}
		if v := getIntParam(r, "processes", 0); v != 0 {
			body["processes"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("daemon-delete",
		mcp.WithDescription("Supprime un processus en arriere-plan."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("daemonId", mcp.Required(), mcp.Description("ID du daemon")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		daemonId := getIntParam(r, "daemonId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%d", org, serverId, daemonId), nil
	}))

	s.AddTool(mcp.NewTool("daemon-log",
		mcp.WithDescription("Recupere les logs d'un processus en arriere-plan."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("daemonId", mcp.Required(), mcp.Description("ID du daemon")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		daemonId := getIntParam(r, "daemonId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%d/log", org, serverId, daemonId), nil
	}))

	s.AddTool(mcp.NewTool("daemon-restart",
		mcp.WithDescription("Redemarre un processus en arriere-plan."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("daemonId", mcp.Required(), mcp.Description("ID du daemon")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		daemonId := getIntParam(r, "daemonId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/background-processes/%d/actions", org, serverId, daemonId),
			map[string]interface{}{"action": "restart"}
	}))

	// =====================================================================
	// Database
	// =====================================================================

	s.AddTool(mcp.NewTool("database-schema-list",
		mcp.WithDescription("Liste les schemas de base de donnees d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/schemas", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("database-schema-create",
		mcp.WithDescription("Cree un nouveau schema de base de donnees."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom du schema")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/schemas", org, serverId),
			map[string]interface{}{"name": r.GetString("name", "")}
	}))

	s.AddTool(mcp.NewTool("database-schema-delete",
		mcp.WithDescription("Supprime un schema de base de donnees."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("databaseId", mcp.Required(), mcp.Description("ID du schema")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		databaseId := getIntParam(r, "databaseId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/schemas/%d", org, serverId, databaseId), nil
	}))

	s.AddTool(mcp.NewTool("database-user-list",
		mcp.WithDescription("Liste les utilisateurs de base de donnees d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/users", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("database-user-create",
		mcp.WithDescription("Cree un nouvel utilisateur de base de donnees."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de l'utilisateur")),
		mcp.WithString("password", mcp.Required(), mcp.Description("Mot de passe")),
		mcp.WithString("databases", mcp.Description("IDs des bases de donnees separees par des virgules")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"name":     r.GetString("name", ""),
			"password": r.GetString("password", ""),
		}
		if v := getParam(r, "databases", ""); v != "" {
			dbs := strings.Split(v, ",")
			for i := range dbs {
				dbs[i] = strings.TrimSpace(dbs[i])
			}
			body["databases"] = dbs
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/database/users", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("database-user-delete",
		mcp.WithDescription("Supprime un utilisateur de base de donnees."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("userId", mcp.Required(), mcp.Description("ID de l'utilisateur")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		userId := getIntParam(r, "userId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/users/%d", org, serverId, userId), nil
	}))

	// =====================================================================
	// SSH Keys
	// =====================================================================

	s.AddTool(mcp.NewTool("ssh-key-list",
		mcp.WithDescription("Liste les cles SSH d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("ssh-key-create",
		mcp.WithDescription("Ajoute une cle SSH a un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de la cle")),
		mcp.WithString("key", mcp.Required(), mcp.Description("Contenu de la cle publique SSH")),
		mcp.WithString("username", mcp.Description("Utilisateur systeme associe")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"name": r.GetString("name", ""),
			"key":  r.GetString("key", ""),
		}
		if v := getParam(r, "username", ""); v != "" {
			body["username"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("ssh-key-delete",
		mcp.WithDescription("Supprime une cle SSH d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("keyId", mcp.Required(), mcp.Description("ID de la cle SSH")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		keyId := getIntParam(r, "keyId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/ssh-keys/%d", org, serverId, keyId), nil
	}))

	// =====================================================================
	// Firewall Rules
	// =====================================================================

	s.AddTool(mcp.NewTool("firewall-list",
		mcp.WithDescription("Liste les regles de pare-feu d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("firewall-create",
		mcp.WithDescription("Cree une nouvelle regle de pare-feu."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de la regle")),
		mcp.WithNumber("port", mcp.Required(), mcp.Description("Numero de port")),
		mcp.WithString("ipAddress", mcp.Description("Adresse IP autorisee (vide = toutes)")),
		mcp.WithString("type", mcp.Description("Type de regle (allow, deny)")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"name": r.GetString("name", ""),
			"port": getIntParam(r, "port", 0),
		}
		if v := getParam(r, "ipAddress", ""); v != "" {
			body["ip_address"] = v
		}
		if v := getParam(r, "type", ""); v != "" {
			body["type"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("firewall-delete",
		mcp.WithDescription("Supprime une regle de pare-feu."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("ruleId", mcp.Required(), mcp.Description("ID de la regle")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		ruleId := getIntParam(r, "ruleId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/firewall-rules/%d", org, serverId, ruleId), nil
	}))

	// =====================================================================
	// Scheduled Jobs (Cron)
	// =====================================================================

	s.AddTool(mcp.NewTool("cron-list",
		mcp.WithDescription("Liste les taches planifiees d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("cron-create",
		mcp.WithDescription("Cree une nouvelle tache planifiee."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("command", mcp.Required(), mcp.Description("Commande a executer")),
		mcp.WithString("frequency", mcp.Required(), mcp.Description("Frequence (minutely, hourly, daily, weekly, monthly, custom)")),
		mcp.WithString("user", mcp.Description("Utilisateur systeme (defaut: forge)")),
		mcp.WithString("cron", mcp.Description("Expression cron personnalisee (si frequency=custom)")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"command":   r.GetString("command", ""),
			"frequency": r.GetString("frequency", ""),
		}
		if v := getParam(r, "user", ""); v != "" {
			body["user"] = v
		}
		if v := getParam(r, "cron", ""); v != "" {
			body["cron"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("cron-delete",
		mcp.WithDescription("Supprime une tache planifiee."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("jobId", mcp.Required(), mcp.Description("ID de la tache")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		jobId := getIntParam(r, "jobId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs/%d", org, serverId, jobId), nil
	}))

	s.AddTool(mcp.NewTool("cron-output",
		mcp.WithDescription("Recupere la sortie d'une tache planifiee."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("jobId", mcp.Required(), mcp.Description("ID de la tache")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		jobId := getIntParam(r, "jobId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/scheduled-jobs/%d/output", org, serverId, jobId), nil
	}))

	// =====================================================================
	// Scheduled Jobs (site-level)
	// =====================================================================

	s.AddTool(mcp.NewTool("cron-site-list",
		mcp.WithDescription("Liste les taches planifiees d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("cron-site-get",
		mcp.WithDescription("Obtient les details d'une tache planifiee d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("jobId", mcp.Required(), mcp.Description("ID de la tache")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		jobId := getIntParam(r, "jobId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%d", org, serverId, siteId, jobId), nil
	}))

	s.AddTool(mcp.NewTool("cron-site-create",
		mcp.WithDescription("Cree une nouvelle tache planifiee pour un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("command", mcp.Required(), mcp.Description("Commande a executer")),
		mcp.WithString("frequency", mcp.Required(), mcp.Description("Frequence (minutely, hourly, daily, weekly, monthly, custom)")),
		mcp.WithString("user", mcp.Description("Utilisateur systeme (defaut: forge)")),
		mcp.WithString("cron", mcp.Description("Expression cron personnalisee (si frequency=custom)")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		body := map[string]interface{}{
			"command":   r.GetString("command", ""),
			"frequency": r.GetString("frequency", ""),
		}
		if v := getParam(r, "user", ""); v != "" {
			body["user"] = v
		}
		if v := getParam(r, "cron", ""); v != "" {
			body["cron"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs", org, serverId, siteId), body
	}))

	s.AddTool(mcp.NewTool("cron-site-delete",
		mcp.WithDescription("Supprime une tache planifiee d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("jobId", mcp.Required(), mcp.Description("ID de la tache")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		jobId := getIntParam(r, "jobId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%d", org, serverId, siteId, jobId), nil
	}))

	s.AddTool(mcp.NewTool("cron-site-output",
		mcp.WithDescription("Recupere la sortie d'une tache planifiee d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("jobId", mcp.Required(), mcp.Description("ID de la tache")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		jobId := getIntParam(r, "jobId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/scheduled-jobs/%d/output", org, serverId, siteId, jobId), nil
	}))

	// =====================================================================
	// Recipes
	// =====================================================================

	s.AddTool(mcp.NewTool("recipe-list",
		mcp.WithDescription("Liste les recettes de l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/recipes", org), nil
	}))

	s.AddTool(mcp.NewTool("recipe-get",
		mcp.WithDescription("Obtient les details d'une recette."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("recipeId", mcp.Required(), mcp.Description("ID de la recette")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		recipeId := getIntParam(r, "recipeId", 0)
		return fmt.Sprintf("/orgs/%s/recipes/%d", org, recipeId), nil
	}))

	s.AddTool(mcp.NewTool("recipe-create",
		mcp.WithDescription("Cree une nouvelle recette (script a executer sur des serveurs)."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de la recette")),
		mcp.WithString("user", mcp.Description("Utilisateur systeme (defaut: root)")),
		mcp.WithString("script", mcp.Required(), mcp.Description("Contenu du script")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		body := map[string]interface{}{
			"name":   r.GetString("name", ""),
			"script": r.GetString("script", ""),
		}
		if v := getParam(r, "user", ""); v != "" {
			body["user"] = v
		}
		return fmt.Sprintf("/orgs/%s/recipes", org), body
	}))

	s.AddTool(mcp.NewTool("recipe-delete",
		mcp.WithDescription("Supprime une recette."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("recipeId", mcp.Required(), mcp.Description("ID de la recette")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		recipeId := getIntParam(r, "recipeId", 0)
		return fmt.Sprintf("/orgs/%s/recipes/%d", org, recipeId), nil
	}))

	s.AddTool(mcp.NewTool("recipe-run",
		mcp.WithDescription("Execute une recette sur un ou plusieurs serveurs."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("recipeId", mcp.Required(), mcp.Description("ID de la recette")),
		mcp.WithString("servers", mcp.Required(), mcp.Description("IDs des serveurs separes par des virgules")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		recipeId := getIntParam(r, "recipeId", 0)
		serverStrs := strings.Split(r.GetString("servers", ""), ",")
		var serverIds []int
		for _, s := range serverStrs {
			s = strings.TrimSpace(s)
			if id, err := strconv.Atoi(s); err == nil {
				serverIds = append(serverIds, id)
			}
		}
		return fmt.Sprintf("/orgs/%s/recipes/%d/runs", org, recipeId),
			map[string]interface{}{"servers": serverIds}
	}))

	// =====================================================================
	// Backups
	// =====================================================================

	s.AddTool(mcp.NewTool("backup-config-list",
		mcp.WithDescription("Liste les configurations de sauvegarde d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/backups", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("backup-config-create",
		mcp.WithDescription("Cree une nouvelle configuration de sauvegarde."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("providerId", mcp.Required(), mcp.Description("ID du fournisseur de stockage")),
		mcp.WithString("databases", mcp.Description("IDs des bases de donnees separes par des virgules")),
		mcp.WithString("frequency", mcp.Description("Frequence de sauvegarde")),
		mcp.WithString("email", mcp.Description("Email de notification")),
		mcp.WithNumber("retention", mcp.Description("Nombre de sauvegardes a conserver")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"provider_id": getIntParam(r, "providerId", 0),
		}
		if v := getParam(r, "databases", ""); v != "" {
			dbs := strings.Split(v, ",")
			for i := range dbs {
				dbs[i] = strings.TrimSpace(dbs[i])
			}
			body["databases"] = dbs
		}
		if v := getParam(r, "frequency", ""); v != "" {
			body["frequency"] = v
		}
		if v := getParam(r, "email", ""); v != "" {
			body["email"] = v
		}
		if v := getIntParam(r, "retention", 0); v != 0 {
			body["retention"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/database/backups", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("backup-config-delete",
		mcp.WithDescription("Supprime une configuration de sauvegarde."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("configId", mcp.Required(), mcp.Description("ID de la configuration")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		configId := getIntParam(r, "configId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%d", org, serverId, configId), nil
	}))

	s.AddTool(mcp.NewTool("backup-instance-list",
		mcp.WithDescription("Liste les instances de sauvegarde d'une configuration."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("configId", mcp.Required(), mcp.Description("ID de la configuration de sauvegarde")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		configId := getIntParam(r, "configId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%d/instances", org, serverId, configId), nil
	}))

	s.AddTool(mcp.NewTool("backup-instance-restore",
		mcp.WithDescription("Restaure une instance de sauvegarde."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("configId", mcp.Required(), mcp.Description("ID de la configuration de sauvegarde")),
		mcp.WithNumber("backupId", mcp.Required(), mcp.Description("ID de l'instance de sauvegarde")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		configId := getIntParam(r, "configId", 0)
		backupId := getIntParam(r, "backupId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/database/backups/%d/instances/%d/restores", org, serverId, configId, backupId), nil
	}))

	// =====================================================================
	// Monitors
	// =====================================================================

	s.AddTool(mcp.NewTool("monitor-list",
		mcp.WithDescription("Liste les moniteurs d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/monitors", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("monitor-create",
		mcp.WithDescription("Cree un nouveau moniteur sur un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("type", mcp.Required(), mcp.Description("Type de moniteur (disk, cpu, memory, etc.)")),
		mcp.WithString("operator", mcp.Required(), mcp.Description("Operateur de comparaison (gte, lte)")),
		mcp.WithNumber("threshold", mcp.Required(), mcp.Description("Seuil de declenchement")),
		mcp.WithNumber("minutes", mcp.Required(), mcp.Description("Duree en minutes avant alerte")),
		mcp.WithString("notify", mcp.Description("Email de notification")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		body := map[string]interface{}{
			"type":      r.GetString("type", ""),
			"operator":  r.GetString("operator", ""),
			"threshold": getIntParam(r, "threshold", 0),
			"minutes":   getIntParam(r, "minutes", 0),
		}
		if v := getParam(r, "notify", ""); v != "" {
			body["notify"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/monitors", org, serverId), body
	}))

	s.AddTool(mcp.NewTool("monitor-delete",
		mcp.WithDescription("Supprime un moniteur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("monitorId", mcp.Required(), mcp.Description("ID du moniteur")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		monitorId := getIntParam(r, "monitorId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/monitors/%d", org, serverId, monitorId), nil
	}))

	// =====================================================================
	// Nginx Templates
	// =====================================================================

	s.AddTool(mcp.NewTool("nginx-template-list",
		mcp.WithDescription("Liste les templates Nginx d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates", org, serverId), nil
	}))

	s.AddTool(mcp.NewTool("nginx-template-get",
		mcp.WithDescription("Obtient les details d'un template Nginx."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("templateId", mcp.Required(), mcp.Description("ID du template")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		templateId := getIntParam(r, "templateId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%d", org, serverId, templateId), nil
	}))

	s.AddTool(mcp.NewTool("nginx-template-create",
		mcp.WithDescription("Cree un nouveau template Nginx."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom du template")),
		mcp.WithString("content", mcp.Required(), mcp.Description("Contenu du template Nginx")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates", org, serverId),
			map[string]interface{}{
				"name":    r.GetString("name", ""),
				"content": r.GetString("content", ""),
			}
	}))

	s.AddTool(mcp.NewTool("nginx-template-update",
		mcp.WithDescription("Met a jour un template Nginx."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("templateId", mcp.Required(), mcp.Description("ID du template")),
		mcp.WithString("name", mcp.Description("Nouveau nom du template")),
		mcp.WithString("content", mcp.Description("Nouveau contenu du template")),
	), makeHandler("PUT", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		templateId := getIntParam(r, "templateId", 0)
		body := map[string]interface{}{}
		if v := getParam(r, "name", ""); v != "" {
			body["name"] = v
		}
		if v := getParam(r, "content", ""); v != "" {
			body["content"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%d", org, serverId, templateId), body
	}))

	s.AddTool(mcp.NewTool("nginx-template-delete",
		mcp.WithDescription("Supprime un template Nginx."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("templateId", mcp.Required(), mcp.Description("ID du template")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		templateId := getIntParam(r, "templateId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/nginx/templates/%d", org, serverId, templateId), nil
	}))

	// =====================================================================
	// Security Rules
	// =====================================================================

	s.AddTool(mcp.NewTool("security-rule-list",
		mcp.WithDescription("Liste les regles de securite (HTTP Basic Auth) d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("security-rule-create",
		mcp.WithDescription("Cree une nouvelle regle de securite sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de la regle")),
		mcp.WithString("path", mcp.Required(), mcp.Description("Chemin a proteger")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules", org, serverId, siteId),
			map[string]interface{}{
				"name": r.GetString("name", ""),
				"path": r.GetString("path", ""),
			}
	}))

	s.AddTool(mcp.NewTool("security-rule-delete",
		mcp.WithDescription("Supprime une regle de securite."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("ruleId", mcp.Required(), mcp.Description("ID de la regle")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		ruleId := getIntParam(r, "ruleId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/security-rules/%d", org, serverId, siteId, ruleId), nil
	}))

	// =====================================================================
	// Redirect Rules
	// =====================================================================

	s.AddTool(mcp.NewTool("redirect-rule-list",
		mcp.WithDescription("Liste les regles de redirection d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("redirect-rule-create",
		mcp.WithDescription("Cree une nouvelle regle de redirection."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("from", mcp.Required(), mcp.Description("URL source de la redirection")),
		mcp.WithString("to", mcp.Required(), mcp.Description("URL de destination")),
		mcp.WithString("type", mcp.Description("Type de redirection (permanent, redirect)")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		body := map[string]interface{}{
			"from": r.GetString("from", ""),
			"to":   r.GetString("to", ""),
		}
		if v := getParam(r, "type", ""); v != "" {
			body["type"] = v
		}
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules", org, serverId, siteId), body
	}))

	s.AddTool(mcp.NewTool("redirect-rule-delete",
		mcp.WithDescription("Supprime une regle de redirection."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("ruleId", mcp.Required(), mcp.Description("ID de la regle")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		ruleId := getIntParam(r, "ruleId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/redirect-rules/%d", org, serverId, siteId, ruleId), nil
	}))

	// =====================================================================
	// Integrations
	// =====================================================================

	s.AddTool(mcp.NewTool("integration-get",
		mcp.WithDescription("Obtient les details d'une integration d'un site (horizon, octane, reverb, inertia, pulse, laravel-maintenance, laravel-scheduler)."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de l'integration (horizon, octane, reverb, inertia, pulse, laravel-maintenance, laravel-scheduler)")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		name := r.GetString("name", "")
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, serverId, siteId, name), nil
	}))

	s.AddTool(mcp.NewTool("integration-install",
		mcp.WithDescription("Installe une integration sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de l'integration a installer")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		name := r.GetString("name", "")
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, serverId, siteId, name), nil
	}))

	s.AddTool(mcp.NewTool("integration-remove",
		mcp.WithDescription("Desinstalle une integration d'un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de l'integration a desinstaller")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		name := r.GetString("name", "")
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/integrations/%s", org, serverId, siteId, name), nil
	}))

	// =====================================================================
	// Teams
	// =====================================================================

	s.AddTool(mcp.NewTool("team-list",
		mcp.WithDescription("Liste les equipes de l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/teams", org), nil
	}))

	s.AddTool(mcp.NewTool("team-get",
		mcp.WithDescription("Obtient les details d'une equipe."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("teamId", mcp.Required(), mcp.Description("ID de l'equipe")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		teamId := getIntParam(r, "teamId", 0)
		return fmt.Sprintf("/orgs/%s/teams/%d", org, teamId), nil
	}))

	s.AddTool(mcp.NewTool("team-create",
		mcp.WithDescription("Cree une nouvelle equipe dans l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom de l'equipe")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/teams", org),
			map[string]interface{}{"name": r.GetString("name", "")}
	}))

	s.AddTool(mcp.NewTool("team-delete",
		mcp.WithDescription("Supprime une equipe."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("teamId", mcp.Required(), mcp.Description("ID de l'equipe")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		teamId := getIntParam(r, "teamId", 0)
		return fmt.Sprintf("/orgs/%s/teams/%d", org, teamId), nil
	}))

	s.AddTool(mcp.NewTool("team-member-list",
		mcp.WithDescription("Liste les membres d'une equipe."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("teamId", mcp.Required(), mcp.Description("ID de l'equipe")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		teamId := getIntParam(r, "teamId", 0)
		return fmt.Sprintf("/orgs/%s/teams/%d/members", org, teamId), nil
	}))

	s.AddTool(mcp.NewTool("team-invite-create",
		mcp.WithDescription("Invite un membre dans une equipe."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("teamId", mcp.Required(), mcp.Description("ID de l'equipe")),
		mcp.WithString("email", mcp.Required(), mcp.Description("Email du membre a inviter")),
		mcp.WithNumber("roleId", mcp.Description("ID du role a attribuer")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		teamId := getIntParam(r, "teamId", 0)
		body := map[string]interface{}{
			"email": r.GetString("email", ""),
		}
		if v := getIntParam(r, "roleId", 0); v != 0 {
			body["role_id"] = v
		}
		return fmt.Sprintf("/orgs/%s/teams/%d/invites", org, teamId), body
	}))

	// =====================================================================
	// Roles
	// =====================================================================

	s.AddTool(mcp.NewTool("role-list",
		mcp.WithDescription("Liste les roles de l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/roles", org), nil
	}))

	s.AddTool(mcp.NewTool("role-get",
		mcp.WithDescription("Obtient les details d'un role."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("roleId", mcp.Required(), mcp.Description("ID du role")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		roleId := getIntParam(r, "roleId", 0)
		return fmt.Sprintf("/orgs/%s/roles/%d", org, roleId), nil
	}))

	s.AddTool(mcp.NewTool("role-create",
		mcp.WithDescription("Cree un nouveau role dans l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Nom du role")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/roles", org),
			map[string]interface{}{"name": r.GetString("name", "")}
	}))

	s.AddTool(mcp.NewTool("role-delete",
		mcp.WithDescription("Supprime un role."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("roleId", mcp.Required(), mcp.Description("ID du role")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		roleId := getIntParam(r, "roleId", 0)
		return fmt.Sprintf("/orgs/%s/roles/%d", org, roleId), nil
	}))

	s.AddTool(mcp.NewTool("role-permissions",
		mcp.WithDescription("Liste les permissions d'un role."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("roleId", mcp.Required(), mcp.Description("ID du role")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		roleId := getIntParam(r, "roleId", 0)
		return fmt.Sprintf("/orgs/%s/roles/%d/permissions", org, roleId), nil
	}))

	// =====================================================================
	// Storage Providers
	// =====================================================================

	s.AddTool(mcp.NewTool("storage-list",
		mcp.WithDescription("Liste les fournisseurs de stockage de l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s/storage-providers", org), nil
	}))

	s.AddTool(mcp.NewTool("storage-create",
		mcp.WithDescription("Ajoute un fournisseur de stockage a l'organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithString("provider", mcp.Required(), mcp.Description("Type de fournisseur (s3, spaces, backblaze, custom-s3)")),
		mcp.WithString("credentials", mcp.Required(), mcp.Description("Credentials en JSON (cles d'acces, region, bucket, etc.)")),
	), makeHandlerRaw("POST", func(r mcp.CallToolRequest) (string, []byte) {
		org := getParam(r, "organization", resolveOrganization())
		// Build a wrapper that includes provider + credentials
		creds := r.GetString("credentials", "{}")
		var credsMap map[string]interface{}
		if err := json.Unmarshal([]byte(creds), &credsMap); err != nil {
			credsMap = map[string]interface{}{}
		}
		body := map[string]interface{}{
			"provider":    r.GetString("provider", ""),
			"credentials": credsMap,
		}
		data, _ := json.Marshal(body)
		return fmt.Sprintf("/orgs/%s/storage-providers", org), data
	}))

	s.AddTool(mcp.NewTool("storage-delete",
		mcp.WithDescription("Supprime un fournisseur de stockage."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("storageId", mcp.Required(), mcp.Description("ID du fournisseur de stockage")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		storageId := getIntParam(r, "storageId", 0)
		return fmt.Sprintf("/orgs/%s/storage-providers/%d", org, storageId), nil
	}))

	// =====================================================================
	// Commands
	// =====================================================================

	s.AddTool(mcp.NewTool("command-list",
		mcp.WithDescription("Liste l'historique des commandes executees sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands", org, serverId, siteId), nil
	}))

	s.AddTool(mcp.NewTool("command-run",
		mcp.WithDescription("Execute une commande sur un site."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithString("command", mcp.Required(), mcp.Description("Commande a executer")),
	), makeHandler("POST", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands", org, serverId, siteId),
			map[string]interface{}{"command": r.GetString("command", "")}
	}))

	s.AddTool(mcp.NewTool("command-output",
		mcp.WithDescription("Recupere la sortie d'une commande executee."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithNumber("siteId", mcp.Required(), mcp.Description("ID du site")),
		mcp.WithNumber("commandId", mcp.Required(), mcp.Description("ID de la commande")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		siteId := getIntParam(r, "siteId", 0)
		commandId := getIntParam(r, "commandId", 0)
		return fmt.Sprintf("/orgs/%s/servers/%d/sites/%d/commands/%d/output", org, serverId, siteId, commandId), nil
	}))

	// =====================================================================
	// Logs
	// =====================================================================

	s.AddTool(mcp.NewTool("log-get",
		mcp.WithDescription("Recupere un fichier de log d'un serveur par sa cle (nginx_access, nginx_error, php_fpm, etc.)."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("key", mcp.Required(), mcp.Description("Cle du log (nginx_access, nginx_error, php_fpm, etc.)")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		key := r.GetString("key", "")
		return fmt.Sprintf("/orgs/%s/servers/%d/logs/%s", org, serverId, key), nil
	}))

	s.AddTool(mcp.NewTool("log-clear",
		mcp.WithDescription("Efface un fichier de log d'un serveur."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
		mcp.WithNumber("serverId", mcp.Required(), mcp.Description("ID du serveur")),
		mcp.WithString("key", mcp.Required(), mcp.Description("Cle du log a effacer")),
	), makeHandler("DELETE", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		serverId := getIntParam(r, "serverId", 0)
		key := r.GetString("key", "")
		return fmt.Sprintf("/orgs/%s/servers/%d/logs/%s", org, serverId, key), nil
	}))

	// =====================================================================
	// Providers (top-level, no org)
	// =====================================================================

	s.AddTool(mcp.NewTool("provider-list",
		mcp.WithDescription("Liste les fournisseurs cloud disponibles."),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		return "/providers", nil
	}))

	s.AddTool(mcp.NewTool("provider-get",
		mcp.WithDescription("Obtient les details d'un fournisseur cloud."),
		mcp.WithNumber("providerId", mcp.Required(), mcp.Description("ID du fournisseur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		providerId := getIntParam(r, "providerId", 0)
		return fmt.Sprintf("/providers/%d", providerId), nil
	}))

	s.AddTool(mcp.NewTool("provider-regions",
		mcp.WithDescription("Liste les regions disponibles pour un fournisseur cloud."),
		mcp.WithNumber("providerId", mcp.Required(), mcp.Description("ID du fournisseur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		providerId := getIntParam(r, "providerId", 0)
		return fmt.Sprintf("/providers/%d/regions", providerId), nil
	}))

	s.AddTool(mcp.NewTool("provider-sizes",
		mcp.WithDescription("Liste les tailles de serveurs disponibles pour un fournisseur cloud."),
		mcp.WithNumber("providerId", mcp.Required(), mcp.Description("ID du fournisseur")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		providerId := getIntParam(r, "providerId", 0)
		return fmt.Sprintf("/providers/%d/sizes", providerId), nil
	}))

	// =====================================================================
	// User (top-level)
	// =====================================================================

	s.AddTool(mcp.NewTool("user-me",
		mcp.WithDescription("Recupere les informations de l'utilisateur authentifie (endpoint /me)."),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		return "/me", nil
	}))

	s.AddTool(mcp.NewTool("user-show",
		mcp.WithDescription("Recupere les informations detaillees de l'utilisateur authentifie (endpoint /user)."),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		return "/user", nil
	}))

	// =====================================================================
	// Organization
	// =====================================================================

	s.AddTool(mcp.NewTool("organization-show",
		mcp.WithDescription("Recupere les informations d'une organisation."),
		mcp.WithString("organization", mcp.Description("ID de l'organisation")),
	), makeHandler("GET", func(r mcp.CallToolRequest) (string, interface{}) {
		org := getParam(r, "organization", resolveOrganization())
		return fmt.Sprintf("/orgs/%s", org), nil
	}))

	return server.ServeStdio(s)
}

// makeHandler creates a tool handler for JSON-body requests.
func makeHandler(method string, pathFn func(mcp.CallToolRequest) (string, interface{})) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		client, err := resolveClient()
		if err != nil {
			return errorResult(err), nil
		}

		path, body := pathFn(request)

		var data []byte
		switch method {
		case "GET":
			data, err = client.Get(path)
		case "POST":
			if body != nil {
				data, err = client.DoJSON(method, path, body)
			} else {
				data, err = client.Post(path, nil)
			}
		case "PUT":
			if body != nil {
				data, err = client.DoJSON(method, path, body)
			} else {
				data, err = client.Put(path, nil)
			}
		case "PATCH":
			if body != nil {
				data, err = client.DoJSON(method, path, body)
			} else {
				data, err = client.Patch(path, nil)
			}
		case "DELETE":
			data, err = client.Delete(path)
		}

		if err != nil {
			return errorResult(err), nil
		}

		// Pretty-print JSON
		var pretty interface{}
		if json.Unmarshal(data, &pretty) == nil {
			formatted, _ := json.MarshalIndent(pretty, "", "  ")
			return textResult(string(formatted)), nil
		}

		if len(data) == 0 {
			return textResult("OK"), nil
		}
		return textResult(string(data)), nil
	}
}

// makeHandlerRaw creates a tool handler for raw-body requests (pre-serialized JSON).
func makeHandlerRaw(method string, pathFn func(mcp.CallToolRequest) (string, []byte)) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		client, err := resolveClient()
		if err != nil {
			return errorResult(err), nil
		}

		path, rawBody := pathFn(request)

		var data []byte
		switch method {
		case "POST":
			data, err = client.Post(path, strings.NewReader(string(rawBody)))
		case "PATCH":
			data, err = client.Patch(path, strings.NewReader(string(rawBody)))
		case "PUT":
			data, err = client.Put(path, strings.NewReader(string(rawBody)))
		}

		if err != nil {
			return errorResult(err), nil
		}

		var pretty interface{}
		if json.Unmarshal(data, &pretty) == nil {
			formatted, _ := json.MarshalIndent(pretty, "", "  ")
			return textResult(string(formatted)), nil
		}

		if len(data) == 0 {
			return textResult("OK"), nil
		}
		return textResult(string(data)), nil
	}
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: text,
			},
		},
	}
}

func errorResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: fmt.Sprintf("Erreur: %v", err),
			},
		},
	}
}

func getParam(r mcp.CallToolRequest, key, defaultVal string) string {
	if v := r.GetString(key, ""); v != "" {
		return v
	}
	return defaultVal
}

func getIntParam(r mcp.CallToolRequest, key string, defaultVal int) int {
	args := r.GetArguments()
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case string:
			if i, err := strconv.Atoi(n); err == nil {
				return i
			}
		}
	}
	return defaultVal
}

func resolveClient() (*api.Client, error) {
	token := viper.GetString("api-token")

	if token == "" {
		token = resolveTokenFromKeychain()
	}

	if token == "" {
		token = resolveTokenFromConfig()
	}

	if token == "" {
		return nil, fmt.Errorf("aucun token API configure")
	}

	return api.NewClient(token), nil
}

func resolveTokenFromKeychain() string {
	if !keychain.IsAvailable() {
		return ""
	}
	ctx := resolveContextName()
	token, _ := keychain.Get(ctx)
	return token
}

func resolveTokenFromConfig() string {
	cfgPath := viper.GetString("config")
	if cfgPath == "" {
		cfgPath = config.DefaultConfigPath()
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return ""
	}
	ctxName := viper.GetString("context")
	ctx, _, err := config.GetActiveContext(cfg, ctxName)
	if err != nil {
		return ""
	}
	return ctx.APIToken
}

func resolveOrganization() string {
	org := viper.GetString("organization")
	if org != "" {
		return org
	}

	cfgPath := viper.GetString("config")
	if cfgPath == "" {
		cfgPath = config.DefaultConfigPath()
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return ""
	}
	ctxName := viper.GetString("context")
	ctx, _, err := config.GetActiveContext(cfg, ctxName)
	if err != nil || ctx.Organization == "" {
		return ""
	}
	return ctx.Organization
}

func resolveContextName() string {
	ctxName := viper.GetString("context")
	cfgPath := viper.GetString("config")
	if cfgPath == "" {
		cfgPath = config.DefaultConfigPath()
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		if ctxName == "" {
			return "default"
		}
		return ctxName
	}
	_, resolved, _ := config.GetActiveContext(cfg, ctxName)
	return resolved
}
