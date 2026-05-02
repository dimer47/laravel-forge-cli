package keychain

import (
	"testing"
)

func TestAccountName(t *testing.T) {
	tests := []struct {
		context  string
		expected string
	}{
		{"default", "forge-cli:default"},
		{"production", "forge-cli:production"},
		{"staging", "forge-cli:staging"},
		{"client-a", "forge-cli:client-a"},
		{"", "forge-cli:"},
	}

	for _, tt := range tests {
		t.Run(tt.context, func(t *testing.T) {
			result := accountName(tt.context)
			if result != tt.expected {
				t.Errorf("accountName(%q) = %q, want %q", tt.context, result, tt.expected)
			}
		})
	}
}

func TestServiceName(t *testing.T) {
	if serviceName != "forge-cli" {
		t.Errorf("serviceName = %q, want %q", serviceName, "forge-cli")
	}
}
