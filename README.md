# forge-cli

CLI for the [Laravel Forge](https://forge.laravel.com) API — manage your servers, sites, deployments and more from the terminal.

[Documentation en francais](README.fr.md)

## Features

- **257 endpoints** covered: servers, sites, deployments, daemons, databases, SSH keys, firewall rules, scheduled jobs, recipes, and more
- **Secure token storage**: stored in your system's credential manager (macOS Keychain, Windows Credential Manager, Linux Secret Service)
- **Multi-context**: manage multiple Forge accounts
- **Organization switching**: switch between organizations interactively
- **Tags support**: view and manage server tags
- **Flexible output**: table, JSON, YAML, CSV
- **Cross-platform**: macOS, Linux, Windows (amd64 and arm64)
- **MCP integration**: 92 tools for Claude Code, VS Code, JetBrains

## Prerequisites

- A [Laravel Forge](https://forge.laravel.com) account
- A **Forge API token** (created from [Account > API](https://forge.laravel.com/user-profile/api))

## Installation

### Method 1: Download the binary (recommended)

Go to the [Releases](https://github.com/dimer47/laravel-forge-cli/releases/latest) page and download the archive for your platform.

Or with a single command:

**macOS (Apple Silicon — M1/M2/M3/M4):**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_darwin_arm64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**macOS (Intel):**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_darwin_amd64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Linux (amd64):**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_linux_amd64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Linux (arm64 — Raspberry Pi, etc.):**

```bash
curl -sL https://github.com/dimer47/laravel-forge-cli/releases/latest/download/laravel-forge-cli_linux_arm64.tar.gz | tar xz
sudo mv forge-cli /usr/local/bin/
```

**Windows:**

Download `laravel-forge-cli_windows_amd64.zip` from the [Releases](https://github.com/dimer47/laravel-forge-cli/releases/latest) page, extract and add the folder to your `PATH`.

### Method 2: From source (requires Go 1.25+)

```bash
go install github.com/dimer47/laravel-forge-cli@latest
```

### Method 3: Build locally

```bash
git clone https://github.com/dimer47/laravel-forge-cli.git
cd laravel-forge-cli
go build -o forge-cli .
./forge-cli version
```

### Verify installation

```bash
forge-cli version
# forge-cli version 0.1.0 (commit: abc1234, built: 2026-05-02T10:00:00Z)
```

## Updating

```bash
# Update to the latest version
forge-cli self-update

# Check for updates without installing
forge-cli self-update --check
```

## Quick Start

### 1. Get a Forge API token

1. Log in to [Laravel Forge](https://forge.laravel.com)
2. Go to **Account > API**
3. Create a new API token
4. Copy the token (`eyJ...`)

### 2. Configure the CLI

```bash
forge-cli auth login --token "eyJ..."
```

The CLI will automatically fetch your organizations and let you choose one:

```
Organizations available:
  1. My Company (my-company)
  2. Personal (personal-abc)
Choose [1-2]: 1

Context "default" configured:
  Organization : my-company
  Token        : stored in system credential manager
```

> **Note:** Forge JWT tokens are very long. Always use `--token "..."` instead of the interactive prompt to avoid terminal truncation.

### 3. Test it

```bash
# List your servers
forge-cli server list

# JSON output
forge-cli server list --json

# Check auth status
forge-cli auth status
```

## Configuration

### Token resolution priority

| Priority | Source | Use case |
|----------|--------|----------|
| 1 | Flag `--api-token` | One-off tests |
| 2 | Env var `FORGE_CLI_API_TOKEN` | CI/CD, scripts |
| 3 | System credential manager | Daily use (via `auth login`) |

### Switching organizations

```bash
# Switch organization interactively (fetches from API)
forge-cli organization switch

# Override for a single command
forge-cli server list --organization other-org
```

### Multi-context (multiple Forge accounts)

```bash
# Configure a "work" context
forge-cli auth login --token "eyJ..." --name work

# Configure a "personal" context
forge-cli auth login --token "eyJ..." --name personal

# List all contexts (* = active)
forge-cli auth list

# Switch context
forge-cli auth switch personal

# Check status
forge-cli auth status
```

## Usage

### Servers

```bash
forge-cli server list                                          # List all servers (with tags)
forge-cli server get 12345                                     # Server details
forge-cli server create --name web-1 --provider ocean2 --credential 1 --region nyc1 --size s-1vcpu-1gb --tags "production,web"
forge-cli server update 12345 --tags "production,web,api"      # Update tags
forge-cli server update 12345 --name new-name --timezone Europe/Paris
forge-cli server reboot 12345                                  # Reboot
forge-cli server delete 12345 --confirm                        # Delete
forge-cli server events 12345                                  # View events
```

### Sites

```bash
forge-cli site list --server 12345                             # List sites
forge-cli site get --server 12345 67890                        # Site details
forge-cli site create --server 12345 --domain example.com      # Create
forge-cli site update --server 12345 67890 --php-version php84 # Update
forge-cli site delete --server 12345 67890 --confirm           # Delete
```

### Deployments

```bash
forge-cli deploy now --server 12345 --site 67890               # Deploy
forge-cli deploy status --server 12345 --site 67890            # Status
forge-cli deploy list --server 12345 --site 67890              # History
forge-cli deploy log --server 12345 --site 67890 111           # Deploy log
forge-cli deploy script-get --server 12345 --site 67890        # Get script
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

### Databases

```bash
forge-cli database schema list --server 12345
forge-cli database schema create --server 12345 --name mydb
forge-cli database schema delete --server 12345 456 --confirm
forge-cli database user list --server 12345
forge-cli database user create --server 12345 --name dbuser --password secret
forge-cli database user delete --server 12345 789 --confirm
```

### SSH Keys

```bash
forge-cli ssh-key list --server 12345
forge-cli ssh-key create --server 12345 --name "My Key" --key "ssh-rsa AAAA..."
forge-cli ssh-key delete --server 12345 456 --confirm
```

### Firewall Rules

```bash
forge-cli firewall list --server 12345
forge-cli firewall create --server 12345 --name "Allow HTTP" --port 80
forge-cli firewall delete --server 12345 456 --confirm
```

### Scheduled Jobs

```bash
forge-cli cron list --server 12345
forge-cli cron create --server 12345 --command "php artisan schedule:run" --frequency hourly
forge-cli cron delete --server 12345 456 --confirm
forge-cli cron output --server 12345 456
```

### Recipes

```bash
forge-cli recipe list
forge-cli recipe create --name "Deploy Script" --user root --script "cd /home/forge && git pull"
forge-cli recipe run 123 --servers 456,789
forge-cli recipe delete 123 --confirm
```

### Backups

```bash
forge-cli backup config list --server 12345
forge-cli backup config create --server 12345 --provider-id 1 --databases mydb
forge-cli backup instance list 456 --server 12345
forge-cli backup instance restore 456 789 --server 12345
```

### Other Commands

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

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `FORGE_CLI_API_TOKEN` | Forge API token | — |
| `FORGE_CLI_ORGANIZATION` | Organization slug | config file |
| `FORGE_CLI_OUTPUT` | Output format: `table`, `json`, `yaml`, `csv` | `table` |
| `FORGE_CLI_DEBUG` | Debug mode (`true`/`false`) | `false` |
| `FORGE_CLI_CONFIG` | Config file path | `~/.forge-cli/config.json` |
| `FORGE_CLI_CONTEXT` | Active context | `default` |
| `NO_COLOR` | Disable colors | — |

## Shell Completion

```bash
# Bash
forge-cli completion bash > /etc/bash_completion.d/forge-cli

# Zsh (add to your .zshrc)
forge-cli completion zsh > "${fpath[1]}/_forge-cli"

# Fish
forge-cli completion fish > ~/.config/fish/completions/forge-cli.fish

# PowerShell
forge-cli completion powershell > forge-cli.ps1
```

## MCP Integration (Claude Code, VS Code, JetBrains)

The CLI includes a built-in [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) server exposing **92 tools** for AI assistants.

### Setup

Add to `~/.mcp.json`:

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

> If you already configured the token via `forge-cli auth login`, the MCP server will automatically use your system credential store — no need for env vars.

### Usage in Claude Code

Once configured, you can simply say:

- *"List my Forge servers"*
- *"Deploy site 67890 on server 12345"*
- *"What are the firewall rules on my production server?"*
- *"Add the tag 'production' to server 768034"*

Claude will automatically call the right MCP tools.

## Development

```bash
# Clone
git clone https://github.com/dimer47/laravel-forge-cli.git
cd laravel-forge-cli

# Build
go build -o forge-cli .

# Run tests
go test ./...

# Lint
go vet ./...
```

### Creating a new release

```bash
git tag v0.1.0
git push origin v0.1.0
# GitHub Actions builds and publishes automatically
```

## License

MIT
