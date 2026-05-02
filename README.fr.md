# forge-cli

CLI pour l'API [Laravel Forge](https://forge.laravel.com) — gérez vos serveurs, sites, déploiements et bien plus depuis le terminal.

## Fonctionnalités

- **257 endpoints** couverts : serveurs, sites, déploiements, daemons, bases de données, clés SSH, règles de pare-feu, tâches planifiées, recipes, etc.
- **Token sécurisé** : stocké dans le trousseau système (macOS Keychain, Windows Credential Manager, Linux Secret Service)
- **Multi-contextes** : gérez plusieurs comptes Forge
- **Changement d'organisation** : basculez entre vos organizations de manière interactive
- **Support des tags** : affichez et gérez les tags de vos serveurs
- **Sortie flexible** : table, JSON, YAML, CSV
- **Multi-plateforme** : macOS, Linux, Windows (amd64 et arm64)
- **Intégration MCP** : 92 outils pour Claude Code, VS Code, JetBrains

## Prérequis

- Un compte [Laravel Forge](https://forge.laravel.com)
- Un **token API Forge** (créé depuis [Account > API](https://forge.laravel.com/user-profile/api))

## Installation

### Méthode 1 : Télécharger le binaire (recommandé)

Rendez-vous sur la page [Releases](https://github.com/dimer47/laravel-forge-cli/releases/latest) et téléchargez l'archive correspondant à votre plateforme.

Ou en une commande :

**macOS (Apple Silicon — M1/M2/M3/M4) :**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_darwin_arm64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**macOS (Intel) :**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_darwin_amd64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Linux (amd64) :**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_linux_amd64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Linux (arm64 — Raspberry Pi, etc.) :**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_linux_arm64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Windows :**

Téléchargez `laravel-forge-cli_windows_amd64.zip` depuis la page [Releases](https://github.com/dimer47/laravel-forge-cli/releases/latest), extrayez et ajoutez le dossier à votre `PATH`.

### Méthode 2 : Depuis les sources (Go 1.25+ requis)

```bash
go install github.com/dimer47/laravel-forge-cli@latest
```

### Méthode 3 : Compiler localement

```bash
git clone https://github.com/dimer47/laravel-forge-cli.git
cd laravel-forge-cli
go build -o forge-cli .
./forge-cli version
```

### Vérifier l'installation

```bash
forge-cli version
# forge-cli version 0.1.0 (commit: abc1234, built: 2026-05-02T10:00:00Z)
```

## Mise à jour

```bash
# Mettre à jour vers la dernière version
forge-cli self-update

# Vérifier les mises à jour sans installer
forge-cli self-update --check
```

## Démarrage rapide

### 1. Obtenir un token API Forge

1. Connectez-vous à [Laravel Forge](https://forge.laravel.com)
2. Allez dans **Account > API**
3. Créez un nouveau token API
4. Copiez le token (`eyJ...`)

### 2. Configurer le CLI

```bash
forge-cli auth login --token "eyJ..."
```

Le CLI récupère automatiquement vos organizations et vous propose de choisir :

```
Organizations disponibles :
  1. Ma Société (ma-societe)
  2. Personnel (personnel-abc)
Choisissez [1-2] : 1

Contexte "default" configuré :
  Organization : ma-societe
  Token        : stocké dans le trousseau système
```

> **Note :** Les tokens JWT de Forge sont très longs. Utilisez toujours `--token "..."` plutôt que la saisie interactive pour éviter la troncature du terminal.

### 3. Tester

```bash
# Lister vos serveurs
forge-cli server list

# Sortie JSON
forge-cli server list --json

# Vérifier le statut d'authentification
forge-cli auth status
```

## Configuration

### Priorité de résolution du token

| Priorité | Source | Cas d'usage |
|----------|--------|-------------|
| 1 | Flag `--api-token` | Tests ponctuels |
| 2 | Variable d'env `FORGE_CLI_API_TOKEN` | CI/CD, scripts |
| 3 | Trousseau système | Usage quotidien (via `auth login`) |

### Changer d'organization

```bash
# Changer d'organization interactivement (récupère depuis l'API)
forge-cli organization switch

# Override pour une seule commande
forge-cli server list --organization autre-org
```

### Multi-contextes (plusieurs comptes Forge)

```bash
# Configurer un contexte "travail"
forge-cli auth login --token "eyJ..." --name travail

# Configurer un contexte "perso"
forge-cli auth login --token "eyJ..." --name perso

# Lister les contextes (* = actif)
forge-cli auth list

# Changer de contexte
forge-cli auth switch perso

# Vérifier le statut
forge-cli auth status
```

## Utilisation

### Serveurs

```bash
forge-cli server list                                          # Lister les serveurs (avec tags)
forge-cli server get 12345                                     # Détails d'un serveur
forge-cli server create --name web-1 --provider ocean2 --credential 1 --region nyc1 --size s-1vcpu-1gb --tags "production,web"
forge-cli server update 12345 --tags "production,web,api"      # Modifier les tags
forge-cli server update 12345 --name nouveau-nom --timezone Europe/Paris
forge-cli server reboot 12345                                  # Redémarrer
forge-cli server delete 12345 --confirm                        # Supprimer
forge-cli server events 12345                                  # Événements
```

### Sites

```bash
forge-cli site list --server 12345                             # Lister les sites
forge-cli site get --server 12345 67890                        # Détails
forge-cli site create --server 12345 --domain example.com      # Créer
forge-cli site update --server 12345 67890 --php-version php84 # Modifier
forge-cli site delete --server 12345 67890 --confirm           # Supprimer
```

### Déploiements

```bash
forge-cli deploy now --server 12345 --site 67890               # Déployer
forge-cli deploy status --server 12345 --site 67890            # Statut
forge-cli deploy list --server 12345 --site 67890              # Historique
forge-cli deploy log --server 12345 --site 67890 111           # Log de déploiement
forge-cli deploy script-get --server 12345 --site 67890        # Récupérer le script
forge-cli deploy script-update --server 12345 --site 67890 --file deploy.sh
```

### Daemons (Background Processes)

```bash
forge-cli daemon list --server 12345
forge-cli daemon create --server 12345 --name "Queue Worker" --command "php artisan queue:work" --user forge
forge-cli daemon restart --server 12345 111
forge-cli daemon log --server 12345 111
forge-cli daemon delete --server 12345 111 --confirm
```

### Bases de données

```bash
forge-cli database schema list --server 12345
forge-cli database schema create --server 12345 --name mydb
forge-cli database schema delete --server 12345 456 --confirm
forge-cli database user list --server 12345
forge-cli database user create --server 12345 --name dbuser --password secret
forge-cli database user delete --server 12345 789 --confirm
```

### Clés SSH

```bash
forge-cli ssh-key list --server 12345
forge-cli ssh-key create --server 12345 --name "Ma Clé" --key "ssh-rsa AAAA..."
forge-cli ssh-key delete --server 12345 456 --confirm
```

### Pare-feu

```bash
forge-cli firewall list --server 12345
forge-cli firewall create --server 12345 --name "Allow HTTP" --port 80
forge-cli firewall delete --server 12345 456 --confirm
```

### Tâches planifiées

```bash
forge-cli cron list --server 12345
forge-cli cron create --server 12345 --command "php artisan schedule:run" --frequency hourly
forge-cli cron delete --server 12345 456 --confirm
forge-cli cron output --server 12345 456
```

### Recipes

```bash
forge-cli recipe list
forge-cli recipe create --name "Script de déploiement" --user root --script "cd /home/forge && git pull"
forge-cli recipe run 123 --servers 456,789
forge-cli recipe delete 123 --confirm
```

### Sauvegardes

```bash
forge-cli backup config list --server 12345
forge-cli backup config create --server 12345 --provider-id 1 --databases mydb
forge-cli backup instance list 456 --server 12345
forge-cli backup instance restore 456 789 --server 12345
```

### Autres commandes

```bash
forge-cli monitor list --server 12345
forge-cli nginx-template list --server 12345
forge-cli security list --server 12345 --site 67890
forge-cli redirect list --server 12345 --site 67890
forge-cli integration horizon get --server 12345 --site 67890
forge-cli command list --server 12345 --site 67890
forge-cli team list
forge-cli role list
forge-cli provider list
forge-cli storage list
forge-cli organization list
forge-cli organization show
forge-cli user me
```

## Variables d'environnement

| Variable | Description | Défaut |
|----------|-------------|--------|
| `FORGE_CLI_API_TOKEN` | Token API Forge | — |
| `FORGE_CLI_ORGANIZATION` | Slug de l'organization | fichier config |
| `FORGE_CLI_OUTPUT` | Format de sortie : `table`, `json`, `yaml`, `csv` | `table` |
| `FORGE_CLI_DEBUG` | Mode debug (`true`/`false`) | `false` |
| `FORGE_CLI_CONFIG` | Chemin du fichier de configuration | `~/.forge-cli/config.json` |
| `FORGE_CLI_CONTEXT` | Contexte actif | `default` |
| `NO_COLOR` | Désactive les couleurs | — |

## Autocomplétion

```bash
# Bash
forge-cli completion bash > /etc/bash_completion.d/forge-cli

# Zsh (ajouter dans votre .zshrc)
forge-cli completion zsh > "${fpath[1]}/_forge-cli"

# Fish
forge-cli completion fish > ~/.config/fish/completions/forge-cli.fish

# PowerShell
forge-cli completion powershell > forge-cli.ps1
```

## Intégration MCP (Claude Code, VS Code, JetBrains)

Le CLI inclut un serveur [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) intégré exposant **92 outils** pour les assistants IA.

### Configuration

Ajoutez dans `~/.mcp.json` :

```json
{
  "mcpServers": {
    "forge": {
      "command": "forge-cli",
      "args": ["mcp-serve"]
    }
  }
}
```

> Si vous avez déjà configuré le token via `forge-cli auth login`, le serveur MCP utilisera automatiquement votre trousseau système — pas besoin de variable d'environnement.

### Utilisation dans Claude Code

Une fois configuré, vous pouvez simplement dire :

- *"Liste mes serveurs Forge"*
- *"Déploie le site 67890 sur le serveur 12345"*
- *"Quelles sont les règles de pare-feu sur mon serveur de production ?"*
- *"Ajoute le tag 'production' au serveur 768034"*

Claude appellera automatiquement les bons outils MCP.

## Développement

```bash
# Cloner
git clone https://github.com/dimer47/laravel-forge-cli.git
cd laravel-forge-cli

# Compiler
go build -o forge-cli .

# Lancer les tests
go test ./...

# Lint
go vet ./...
```

### Créer une release

```bash
git tag v0.1.0
git push origin v0.1.0
# GitHub Actions compile et publie automatiquement
```

## Licence

MIT
