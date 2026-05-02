package auth

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/config"
	"github.com/dimer47/laravel-forge-cli/internal/keychain"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// orgInfo holds the name and slug of an organization fetched from the API.
type orgInfo struct {
	Name string
	Slug string
}

// NewCmdAuth returns the auth command group.
func NewCmdAuth() *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Gestion de l'authentification et des contextes",
		Long: `Commandes pour gérer l'authentification auprès de l'API Laravel Forge.

Le token API est stocké de façon sécurisée dans le trousseau système
(macOS Keychain, Windows Credential Manager, Linux Secret Service).
Il n'est jamais écrit en clair sur le disque.

Priorité de résolution du token :
  1. Flag --api-token
  2. Variable d'environnement FORGE_CLI_API_TOKEN
  3. Trousseau système (via 'forge-cli auth login')`,
	}

	authCmd.AddCommand(newLoginCmd())
	authCmd.AddCommand(newStatusCmd())
	authCmd.AddCommand(newSwitchCmd())
	authCmd.AddCommand(newListCmd())
	authCmd.AddCommand(newRemoveCmd())

	return authCmd
}

func newLoginCmd() *cobra.Command {
	var (
		flagToken string
		flagOrg   string
		flagName  string
	)

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Configure l'authentification Forge",
		Long: `Configure l'authentification auprès de l'API Laravel Forge.

Utilisation :
  forge-cli auth login --token "eyJ..."

Le CLI récupère automatiquement vos organizations et vous propose
de choisir celle à utiliser par défaut.

Options :
  forge-cli auth login --token "eyJ..." --org "mon-org"   # Skip la sélection
  forge-cli auth login --token "eyJ..." --name production  # Contexte nommé

Le token est stocké dans le trousseau système (chiffré).
Si un token existe déjà pour ce contexte, il est remplacé.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !keychain.IsAvailable() {
				return fmt.Errorf("le trousseau système n'est pas disponible (macOS Keychain, Windows Credential Manager, ou Linux Secret Service requis)")
			}

			reader := bufio.NewReaderSize(os.Stdin, 1024*1024)

			contextName := flagName
			token := flagToken
			organization := flagOrg

			// Demander le contexte si pas fourni
			if contextName == "" {
				fmt.Print("Nom du contexte (default) : ")
				line, _ := reader.ReadString('\n')
				contextName = strings.TrimSpace(line)
			}
			if contextName == "" {
				contextName = "default"
			}

			// Demander le token si pas fourni
			if token == "" {
				fmt.Println("Token API Forge (collez le token puis appuyez sur Entrée) :")
				line, _ := reader.ReadString('\n')
				token = strings.TrimSpace(line)
			}
			if token == "" {
				return fmt.Errorf("le token API ne peut pas être vide.\nAstuce : utilisez --token \"eyJ...\" pour les tokens longs que le terminal tronque")
			}

			// Sélection de l'organization
			if organization == "" {
				// Récupérer les organizations depuis l'API avec le token fourni
				client := api.NewClient(token)
				orgs, err := fetchOrganizations(client)
				if err != nil {
					return fmt.Errorf("impossible de récupérer les organizations : %w", err)
				}

				if len(orgs) == 0 {
					return fmt.Errorf("aucune organization trouvée pour ce token")
				}

				if len(orgs) == 1 {
					organization = orgs[0].Slug
					fmt.Printf("Organization détectée : %s (%s)\n", orgs[0].Name, orgs[0].Slug)
				} else {
					fmt.Println("\nOrganizations disponibles :")
					for i, org := range orgs {
						fmt.Printf("  %d. %s (%s)\n", i+1, org.Name, org.Slug)
					}
					fmt.Printf("\nChoisissez [1-%d] : ", len(orgs))
					line, _ := reader.ReadString('\n')
					choice := strings.TrimSpace(line)

					idx, err := strconv.Atoi(choice)
					if err != nil || idx < 1 || idx > len(orgs) {
						return fmt.Errorf("choix invalide : %q", choice)
					}
					organization = orgs[idx-1].Slug
				}
			}

			// Stocker le token dans le Keychain
			if err := keychain.Set(contextName, token); err != nil {
				return fmt.Errorf("erreur Keychain : %w", err)
			}

			// Charger ou créer la configuration
			cfgPath := viper.GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				cfg = &config.Config{
					Contexts: make(map[string]config.Context),
				}
			}

			cfg.Contexts[contextName] = config.Context{
				Organization: organization,
			}
			cfg.DefaultContext = contextName

			if err := cfg.Save(cfgPath); err != nil {
				return fmt.Errorf("erreur lors de la sauvegarde de la configuration : %w", err)
			}

			fmt.Printf("\nContexte %q configuré :\n", contextName)
			fmt.Printf("  Organization : %s\n", organization)
			fmt.Printf("  Token        : stocké dans le trousseau système\n")
			return nil
		},
	}

	cmd.Flags().StringVar(&flagToken, "token", "", "Token API Forge (JWT)")
	cmd.Flags().StringVar(&flagOrg, "org", "", "Organization slug (skip la sélection automatique)")
	cmd.Flags().StringVar(&flagName, "name", "", "Nom du contexte (default: \"default\")")

	return cmd
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Affiche le statut d'authentification du contexte actif",
		RunE: func(cmd *cobra.Command, args []string) error {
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

			fmt.Printf("Contexte actif : %s\n", resolvedName)
			fmt.Printf("Organization   : %s\n", ctx.Organization)

			token := ""
			tokenSource := ""

			if t := viper.GetString("api-token"); t != "" {
				token = t
				tokenSource = "flag/env"
			}

			if token == "" && keychain.IsAvailable() {
				if t, err := keychain.Get(resolvedName); err == nil && t != "" {
					token = t
					tokenSource = "trousseau système"
				}
			}

			if token == "" && ctx.APIToken != "" {
				token = ctx.APIToken
				tokenSource = "config file (legacy, non sécurisé)"
			}

			if token == "" {
				fmt.Printf("Token          : non configuré\n")
				return nil
			}

			masked := maskToken(token)
			fmt.Printf("Token          : %s (source: %s)\n", masked, tokenSource)

			client := api.NewClient(token)
			_, err = client.Get("/me")
			if err != nil {
				fmt.Printf("Statut         : invalide ou expiré (%v)\n", err)
				fmt.Printf("\nPour mettre à jour le token, lancez 'forge-cli auth login'.\n")
			} else {
				fmt.Printf("Statut         : valide\n")
			}

			return nil
		},
	}
}

func newSwitchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "switch <context>",
		Short: "Change le contexte actif",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contextName := args[0]

			cfgPath := viper.GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("impossible de charger la configuration : %w", err)
			}

			if _, ok := cfg.Contexts[contextName]; !ok {
				return fmt.Errorf("le contexte %q n'existe pas dans la configuration", contextName)
			}

			cfg.DefaultContext = contextName

			if err := cfg.Save(cfgPath); err != nil {
				return fmt.Errorf("erreur lors de la sauvegarde de la configuration : %w", err)
			}

			fmt.Printf("Contexte actif changé pour %q.\n", contextName)
			return nil
		},
	}
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Affiche tous les contextes configurés",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath := viper.GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("impossible de charger la configuration : %w", err)
			}

			if len(cfg.Contexts) == 0 {
				fmt.Println("Aucun contexte configuré.")
				return nil
			}

			for name, ctx := range cfg.Contexts {
				prefix := "  "
				if name == cfg.DefaultContext {
					prefix = "* "
				}

				tokenStatus := "pas de token"
				if keychain.IsAvailable() {
					if t, err := keychain.Get(name); err == nil && t != "" {
						tokenStatus = "token dans trousseau"
					}
				}
				if ctx.APIToken != "" {
					tokenStatus = "token dans config (legacy)"
				}

				fmt.Printf("%s%s (organization: %s, %s)\n", prefix, name, ctx.Organization, tokenStatus)
			}

			return nil
		},
	}
}

func newRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <context>",
		Short: "Supprime un contexte et son token du trousseau système",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contextName := args[0]

			cfgPath := viper.GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return fmt.Errorf("impossible de charger la configuration : %w", err)
			}

			if _, ok := cfg.Contexts[contextName]; !ok {
				return fmt.Errorf("le contexte %q n'existe pas dans la configuration", contextName)
			}

			if keychain.IsAvailable() {
				if err := keychain.Delete(contextName); err != nil {
					fmt.Fprintf(os.Stderr, "Avertissement : impossible de supprimer le token du trousseau système : %v\n", err)
				}
			}

			delete(cfg.Contexts, contextName)

			if cfg.DefaultContext == contextName {
				cfg.DefaultContext = ""
			}

			if err := cfg.Save(cfgPath); err != nil {
				return fmt.Errorf("erreur lors de la sauvegarde de la configuration : %w", err)
			}

			fmt.Printf("Contexte %q supprimé (token retiré du trousseau système).\n", contextName)
			return nil
		},
	}
}

func maskToken(token string) string {
	if len(token) <= 8 {
		return "****"
	}
	return "****" + token[len(token)-8:]
}

// fetchOrganizations retrieves the list of organizations from the Forge API.
func fetchOrganizations(client *api.Client) ([]orgInfo, error) {
	body, err := client.Get("/orgs")
	if err != nil {
		return nil, err
	}

	data, err := api.ExtractDataArray(body)
	if err != nil {
		return nil, err
	}

	var orgs []orgInfo
	for _, item := range data {
		name, _ := item["name"].(string)
		slug, _ := item["slug"].(string)
		if slug != "" {
			orgs = append(orgs, orgInfo{Name: name, Slug: slug})
		}
	}

	return orgs, nil
}

// FetchOrganizations is the exported version for use by other packages (e.g. organization switch).
func FetchOrganizations(client *api.Client) ([]orgInfo, error) {
	return fetchOrganizations(client)
}

// OrgInfo re-exports orgInfo for other packages.
type OrgInfo = orgInfo

// SelectOrganization prompts the user to pick an organization from a list.
// currentSlug is highlighted as [active]. Returns the chosen slug.
func SelectOrganization(orgs []OrgInfo, currentSlug string) (string, error) {
	reader := bufio.NewReaderSize(os.Stdin, 4096)

	fmt.Println("\nOrganizations disponibles :")
	for i, org := range orgs {
		active := ""
		if org.Slug == currentSlug {
			active = " [active]"
		}
		fmt.Printf("  %d. %s (%s)%s\n", i+1, org.Name, org.Slug, active)
	}
	fmt.Printf("\nChoisissez [1-%d] : ", len(orgs))

	line, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(line)

	idx, err := strconv.Atoi(choice)
	if err != nil || idx < 1 || idx > len(orgs) {
		return "", fmt.Errorf("choix invalide : %q", choice)
	}

	return orgs[idx-1].Slug, nil
}

