package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndSave(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	// Save
	cfg := &Config{
		DefaultContext: "prod",
		Contexts: map[string]Context{
			"prod": {Organization: "my-org", APIToken: "secret"},
		},
	}

	if err := cfg.Save(cfgPath); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify token is NOT written to file
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) == "" {
		t.Fatal("config file is empty")
	}
	// Token should be stripped
	if contains(string(data), "secret") {
		t.Error("token should not be written to config file")
	}

	// Load
	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.DefaultContext != "prod" {
		t.Errorf("expected default context 'prod', got %q", loaded.DefaultContext)
	}

	ctx, ok := loaded.Contexts["prod"]
	if !ok {
		t.Fatal("expected 'prod' context to exist")
	}
	if ctx.Organization != "my-org" {
		t.Errorf("expected organization 'my-org', got %q", ctx.Organization)
	}
	if ctx.APIToken != "" {
		t.Errorf("expected empty token after save/load, got %q", ctx.APIToken)
	}
}

func TestGetActiveContext_Default(t *testing.T) {
	cfg := &Config{
		DefaultContext: "prod",
		Contexts: map[string]Context{
			"prod": {Organization: "my-org"},
		},
	}

	ctx, name, err := GetActiveContext(cfg, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "prod" {
		t.Errorf("expected name 'prod', got %q", name)
	}
	if ctx.Organization != "my-org" {
		t.Errorf("expected org 'my-org', got %q", ctx.Organization)
	}
}

func TestGetActiveContext_Explicit(t *testing.T) {
	cfg := &Config{
		DefaultContext: "prod",
		Contexts: map[string]Context{
			"prod":    {Organization: "prod-org"},
			"staging": {Organization: "staging-org"},
		},
	}

	ctx, name, err := GetActiveContext(cfg, "staging")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "staging" {
		t.Errorf("expected name 'staging', got %q", name)
	}
	if ctx.Organization != "staging-org" {
		t.Errorf("expected org 'staging-org', got %q", ctx.Organization)
	}
}

func TestGetActiveContext_NotFound(t *testing.T) {
	cfg := &Config{
		Contexts: map[string]Context{},
	}

	_, _, err := GetActiveContext(cfg, "missing")
	if err == nil {
		t.Error("expected error for missing context")
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()
	if path == "" {
		t.Error("expected non-empty path")
	}
	if !filepath.IsAbs(path) {
		t.Errorf("expected absolute path, got %q", path)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
