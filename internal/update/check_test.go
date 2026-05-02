package update

import (
	"testing"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		a, b     string
		expected bool
	}{
		{"1.1.0", "1.0.0", true},
		{"2.0.0", "1.9.9", true},
		{"1.0.1", "1.0.0", true},
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "1.0.1", false},
		{"0.9.0", "1.0.0", false},
		{"1.0.0.1", "1.0.0", true},
		{"1.0.0", "1.0.0.1", false},
	}

	for _, tt := range tests {
		result := isNewer(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("isNewer(%q, %q) = %v, want %v", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestCompareVersions_Same(t *testing.T) {
	result := compareVersions("1.0.0", "1.0.0")
	if result != nil {
		t.Error("expected nil for same versions")
	}
}

func TestCompareVersions_NewerAvailable(t *testing.T) {
	result := compareVersions("1.0.0", "1.1.0")
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if !result.UpdateAvailable {
		t.Error("expected UpdateAvailable to be true")
	}
	if result.CurrentVersion != "1.0.0" {
		t.Errorf("expected current 1.0.0, got %s", result.CurrentVersion)
	}
	if result.LatestVersion != "1.1.0" {
		t.Errorf("expected latest 1.1.0, got %s", result.LatestVersion)
	}
}

func TestCompareVersions_OlderAvailable(t *testing.T) {
	result := compareVersions("2.0.0", "1.0.0")
	if result != nil {
		t.Error("expected nil when current is newer")
	}
}

func TestCompareVersions_StripPrefix(t *testing.T) {
	result := compareVersions("v1.0.0", "v1.1.0")
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.CurrentVersion != "1.0.0" {
		t.Errorf("expected current 1.0.0, got %s", result.CurrentVersion)
	}
}

func TestCheck_DevVersion(t *testing.T) {
	result := Check("dev")
	if result != nil {
		t.Error("expected nil for dev version")
	}
}

func TestCheck_EmptyVersion(t *testing.T) {
	result := Check("")
	if result != nil {
		t.Error("expected nil for empty version")
	}
}

func TestFormatUpdateMessage(t *testing.T) {
	msg := formatUpdateMessage("1.0.0", "1.1.0")
	if msg == "" {
		t.Error("expected non-empty message")
	}
	if len(msg) < 10 {
		t.Error("expected meaningful message")
	}
}
