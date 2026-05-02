package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/dimer47/laravel-forge-cli/internal/api"
)

func fixturesDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "testdata", "fixtures")
}

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(), name))
	if err != nil {
		t.Fatalf("failed to load fixture %s: %v", name, err)
	}
	return data
}

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *ServerOptions) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	opts := &ServerOptions{
		GetClient: func() (*api.Client, error) {
			return api.NewClient("test-token", api.WithBaseURL(srv.URL)), nil
		},
		GetOutputFormat: func() string { return "json" },
		GetOrganization: func() string { return "test-org" },
	}
	return srv, opts
}

func TestServerList(t *testing.T) {
	fixture := loadFixture(t, "server_list.json")
	_, opts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/orgs/test-org/servers" {
			t.Errorf("expected path /orgs/test-org/servers, got %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-token" {
			t.Errorf("expected Bearer test-token, got %s", auth)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusOK)
		w.Write(fixture)
	})

	cmd := NewCmdServer(opts)
	cmd.SetArgs([]string{"list"})
	cmd.SetOut(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServerGet(t *testing.T) {
	fixture := loadFixture(t, "server_get.json")
	_, opts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/orgs/test-org/servers/768034" {
			t.Errorf("expected path /orgs/test-org/servers/768034, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusOK)
		w.Write(fixture)
	})

	cmd := NewCmdServer(opts)
	cmd.SetArgs([]string{"get", "768034"})
	cmd.SetOut(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServerDelete(t *testing.T) {
	_, opts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/orgs/test-org/servers/768034" {
			t.Errorf("expected path /orgs/test-org/servers/768034, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	cmd := NewCmdServer(opts)
	cmd.SetArgs([]string{"delete", "768034", "--confirm"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServerReboot(t *testing.T) {
	_, opts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/orgs/test-org/servers/768034/actions" {
			t.Errorf("expected path /orgs/test-org/servers/768034/actions, got %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var parsed map[string]interface{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			t.Fatalf("invalid JSON body: %v", err)
		}
		if parsed["action"] != "reboot" {
			t.Errorf("expected action=reboot, got %v", parsed["action"])
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})

	cmd := NewCmdServer(opts)
	cmd.SetArgs([]string{"reboot", "768034"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServerEvents(t *testing.T) {
	_, opts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/orgs/test-org/servers/768034/events" {
			t.Errorf("expected path /orgs/test-org/servers/768034/events, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data":[]}`))
	})

	cmd := NewCmdServer(opts)
	cmd.SetArgs([]string{"events", "768034"})
	cmd.SetOut(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
