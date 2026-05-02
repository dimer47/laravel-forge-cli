package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/dimer47/laravel-forge-cli/cmd/archive"
	"github.com/dimer47/laravel-forge-cli/cmd/auth"
	"github.com/dimer47/laravel-forge-cli/cmd/backup"
	"github.com/dimer47/laravel-forge-cli/cmd/command"
	"github.com/dimer47/laravel-forge-cli/cmd/composer_credential"
	"github.com/dimer47/laravel-forge-cli/cmd/cron"
	"github.com/dimer47/laravel-forge-cli/cmd/daemon"
	"github.com/dimer47/laravel-forge-cli/cmd/database"
	"github.com/dimer47/laravel-forge-cli/cmd/deploy"
	"github.com/dimer47/laravel-forge-cli/cmd/domain"
	"github.com/dimer47/laravel-forge-cli/cmd/environment"
	"github.com/dimer47/laravel-forge-cli/cmd/firewall"
	"github.com/dimer47/laravel-forge-cli/cmd/forge_recipe"
	"github.com/dimer47/laravel-forge-cli/cmd/global_site"
	"github.com/dimer47/laravel-forge-cli/cmd/integration"
	cmdlog "github.com/dimer47/laravel-forge-cli/cmd/log"
	mcp_cmd "github.com/dimer47/laravel-forge-cli/cmd/mcp"
	"github.com/dimer47/laravel-forge-cli/cmd/monitor"
	"github.com/dimer47/laravel-forge-cli/cmd/nginx_template"
	"github.com/dimer47/laravel-forge-cli/cmd/npm_credential"
	"github.com/dimer47/laravel-forge-cli/cmd/organization"
	"github.com/dimer47/laravel-forge-cli/cmd/permission"
	"github.com/dimer47/laravel-forge-cli/cmd/php"
	"github.com/dimer47/laravel-forge-cli/cmd/provider"
	"github.com/dimer47/laravel-forge-cli/cmd/recipe"
	"github.com/dimer47/laravel-forge-cli/cmd/redirect"
	"github.com/dimer47/laravel-forge-cli/cmd/role"
	"github.com/dimer47/laravel-forge-cli/cmd/security"
	"github.com/dimer47/laravel-forge-cli/cmd/server"
	"github.com/dimer47/laravel-forge-cli/cmd/service"
	"github.com/dimer47/laravel-forge-cli/cmd/site"
	"github.com/dimer47/laravel-forge-cli/cmd/site_extra"
	"github.com/dimer47/laravel-forge-cli/cmd/ssh_key"
	"github.com/dimer47/laravel-forge-cli/cmd/storage"
	"github.com/dimer47/laravel-forge-cli/cmd/team"
	"github.com/dimer47/laravel-forge-cli/cmd/user"
	"github.com/dimer47/laravel-forge-cli/cmd/webhook"
	"github.com/dimer47/laravel-forge-cli/internal/api"
	"github.com/dimer47/laravel-forge-cli/internal/config"
	"github.com/dimer47/laravel-forge-cli/internal/keychain"
	"github.com/dimer47/laravel-forge-cli/internal/update"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "forge-cli",
	Short: "CLI pour l'API Laravel Forge",
	Long: `forge-cli est un outil en ligne de commande pour interagir avec l'API Laravel Forge.

Il permet de gérer les serveurs, sites, déploiements, bases de données,
background processes, clés SSH, règles de pare-feu, tâches planifiées,
et bien d'autres ressources de votre infrastructure Forge,
le tout depuis votre terminal.

Configurez votre token API avec 'forge-cli auth login' ou via la variable
d'environnement FORGE_CLI_API_TOKEN.

Le token est stocké de façon sécurisée dans le trousseau système.`,
}

func init() {
	cobra.OnInitialize(initConfig)

	// Persistent flags
	rootCmd.PersistentFlags().StringP("api-token", "t", "", "Token API Forge (env: FORGE_CLI_API_TOKEN)")
	rootCmd.PersistentFlags().String("organization", "", "Organization slug (env: FORGE_CLI_ORGANIZATION)")
	rootCmd.PersistentFlags().StringP("output", "o", "table", "Format de sortie : table, json, yaml, csv (env: FORGE_CLI_OUTPUT)")
	rootCmd.PersistentFlags().Bool("json", false, "Raccourci pour --output json")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "Mode silencieux")
	rootCmd.PersistentFlags().Bool("debug", false, "Mode debug (env: FORGE_CLI_DEBUG)")
	rootCmd.PersistentFlags().Bool("no-color", false, "Désactive les couleurs (env: NO_COLOR)")
	rootCmd.PersistentFlags().String("config", config.DefaultConfigPath(), "Chemin du fichier de configuration (env: FORGE_CLI_CONFIG)")
	rootCmd.PersistentFlags().StringP("context", "c", "default", "Contexte de configuration à utiliser (env: FORGE_CLI_CONTEXT)")

	// Viper bindings
	_ = viper.BindPFlag("api-token", rootCmd.PersistentFlags().Lookup("api-token"))
	_ = viper.BindPFlag("organization", rootCmd.PersistentFlags().Lookup("organization"))
	_ = viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
	_ = viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
	_ = viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	_ = viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	_ = viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))
	_ = viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
	_ = viper.BindPFlag("context", rootCmd.PersistentFlags().Lookup("context"))

	// Environment variable bindings
	_ = viper.BindEnv("api-token", "FORGE_CLI_API_TOKEN")
	_ = viper.BindEnv("organization", "FORGE_CLI_ORGANIZATION")
	_ = viper.BindEnv("output", "FORGE_CLI_OUTPUT")
	_ = viper.BindEnv("debug", "FORGE_CLI_DEBUG")
	_ = viper.BindEnv("no-color", "NO_COLOR")
	_ = viper.BindEnv("config", "FORGE_CLI_CONFIG")
	_ = viper.BindEnv("context", "FORGE_CLI_CONTEXT")

	// Standard options (with organization)
	stdOpts := func() (func() (*api.Client, error), func() string, func() string) {
		return getClient, getOutputFormat, getOrganization
	}

	gc, gof, gorg := stdOpts()

	// Sub-commands with GetOrganization
	rootCmd.AddCommand(server.NewCmdServer(&server.ServerOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(site.NewCmdSite(&site.SiteOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(deploy.NewCmdDeploy(&deploy.DeployOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(daemon.NewCmdDaemon(&daemon.DaemonOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(database.NewCmdDatabase(&database.DatabaseOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(ssh_key.NewCmdSSHKey(&ssh_key.SSHKeyOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(firewall.NewCmdFirewall(&firewall.FirewallOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(cron.NewCmdCron(&cron.CronOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(recipe.NewCmdRecipe(&recipe.RecipeOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(backup.NewCmdBackup(&backup.BackupOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(monitor.NewCmdMonitor(&monitor.MonitorOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(nginx_template.NewCmdNginxTemplate(&nginx_template.NginxTemplateOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(security.NewCmdSecurity(&security.SecurityOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(redirect.NewCmdRedirect(&redirect.RedirectOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(integration.NewCmdIntegration(&integration.IntegrationOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(team.NewCmdTeam(&team.TeamOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(role.NewCmdRole(&role.RoleOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(storage.NewCmdStorage(&storage.StorageOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(command.NewCmdCommand(&command.CommandOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(cmdlog.NewCmdLog(&cmdlog.LogOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(organization.NewCmdOrganization(&organization.OrganizationOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(php.NewCmdPhp(&php.PhpOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(service.NewCmdService(&service.ServiceOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(domain.NewCmdDomain(&domain.DomainOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(environment.NewCmdEnvironment(&environment.EnvironmentOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(site_extra.NewCmdSiteExtra(&site_extra.SiteExtraOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(webhook.NewCmdWebhook(&webhook.WebhookOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(composer_credential.NewCmdComposerCredential(&composer_credential.ComposerCredentialOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(npm_credential.NewCmdNpmCredential(&npm_credential.NpmCredentialOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))
	rootCmd.AddCommand(archive.NewCmdArchive(&archive.ArchiveOptions{
		GetClient: gc, GetOutputFormat: gof, GetOrganization: gorg,
	}))

	// Sub-commands without GetOrganization
	rootCmd.AddCommand(provider.NewCmdProvider(&provider.ProviderOptions{
		GetClient: gc, GetOutputFormat: gof,
	}))
	rootCmd.AddCommand(user.NewCmdUser(&user.UserOptions{
		GetClient: gc, GetOutputFormat: gof,
	}))
	rootCmd.AddCommand(permission.NewCmdPermission(&permission.PermissionOptions{
		GetClient: gc, GetOutputFormat: gof,
	}))
	rootCmd.AddCommand(forge_recipe.NewCmdForgeRecipe(&forge_recipe.ForgeRecipeOptions{
		GetClient: gc, GetOutputFormat: gof,
	}))
	rootCmd.AddCommand(global_site.NewCmdGlobalSite(&global_site.GlobalSiteOptions{
		GetClient: gc, GetOutputFormat: gof,
	}))

	// Utility commands
	rootCmd.AddCommand(auth.NewCmdAuth())
	rootCmd.AddCommand(mcp_cmd.NewCmdMcpServe())
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newSelfUpdateCmd())
	rootCmd.AddCommand(newCompletionCmd())
}

func initConfig() {
	viper.SetEnvPrefix("FORGE_CLI")
	viper.AutomaticEnv()
}

// Execute runs the root command.
func Execute() {
	// Launch update check in background (non-blocking)
	updateCh := make(chan *update.CheckResult, 1)
	go func() {
		updateCh <- update.Check(Version)
	}()

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	// Print update notice if available (wait max 1s for the goroutine)
	select {
	case result := <-updateCh:
		if result != nil && result.UpdateAvailable {
			fmt.Fprint(os.Stderr, result.Message)
		}
	case <-time.After(1 * time.Second):
	}
}

// getClient resolves the API token and creates an API client.
func getClient() (*api.Client, error) {
	token := viper.GetString("api-token")

	if token == "" {
		token = resolveTokenFromKeychain()
	}

	if token == "" {
		token = resolveTokenFromConfigFile()
	}

	if token == "" {
		return nil, fmt.Errorf("aucun token API configuré. Utilisez --api-token, FORGE_CLI_API_TOKEN, ou 'forge-cli auth login'")
	}

	opts := []api.Option{
		api.WithDebug(viper.GetBool("debug")),
	}

	return api.NewClient(token, opts...), nil
}

func resolveTokenFromKeychain() string {
	if !keychain.IsAvailable() {
		return ""
	}

	contextName := resolveContextName()
	token, err := keychain.Get(contextName)
	if err != nil {
		return ""
	}
	return token
}

func resolveTokenFromConfigFile() string {
	cfgPath := viper.GetString("config")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return ""
	}

	contextName := viper.GetString("context")
	ctx, _, err := config.GetActiveContext(cfg, contextName)
	if err != nil {
		return ""
	}

	return ctx.APIToken
}

func resolveContextName() string {
	contextName := viper.GetString("context")

	cfgPath := viper.GetString("config")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		if contextName == "" {
			return "default"
		}
		return contextName
	}

	_, resolved, _ := config.GetActiveContext(cfg, contextName)
	return resolved
}

// getOutputFormat resolves the output format.
func getOutputFormat() string {
	if viper.GetBool("json") {
		return "json"
	}
	return viper.GetString("output")
}

// getOrganization resolves the organization slug.
func getOrganization() string {
	org := viper.GetString("organization")

	if org == "" {
		cfgPath := viper.GetString("config")
		cfg, err := config.Load(cfgPath)
		if err == nil {
			contextName := viper.GetString("context")
			ctx, _, err := config.GetActiveContext(cfg, contextName)
			if err == nil && ctx.Organization != "" {
				return ctx.Organization
			}
		}
	}

	return org
}
