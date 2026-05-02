package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds the CLI configuration.
type Config struct {
	DefaultContext string             `json:"default_context"`
	Contexts       map[string]Context `json:"contexts"`
}

// Context holds connection details for a Forge account.
type Context struct {
	APIToken     string `json:"api_token,omitempty"` // Legacy: kept for migration
	Organization string `json:"organization"`
}

// Load reads the configuration from the given file path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if cfg.Contexts == nil {
		cfg.Contexts = make(map[string]Context)
	}

	return &cfg, nil
}

// Save writes the configuration to the given file path.
func (c *Config) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	// Strip tokens before saving to file
	sanitized := Config{
		DefaultContext: c.DefaultContext,
		Contexts:       make(map[string]Context, len(c.Contexts)),
	}
	for name, ctx := range c.Contexts {
		sanitized.Contexts[name] = Context{
			Organization: ctx.Organization,
		}
	}

	data, err := json.MarshalIndent(sanitized, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}

	return nil
}

// DefaultConfigPath returns the default path for the configuration file.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".forge-cli", "config.json")
}

// GetActiveContext resolves the active context.
func GetActiveContext(config *Config, contextName string) (*Context, string, error) {
	name := contextName
	if name == "" || name == "default" {
		if config.DefaultContext != "" {
			name = config.DefaultContext
		} else {
			name = "default"
		}
	}

	ctx, ok := config.Contexts[name]
	if !ok {
		return nil, name, fmt.Errorf("context %q not found in configuration", name)
	}

	return &ctx, name, nil
}
