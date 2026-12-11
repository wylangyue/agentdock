//go:build linux

package desktopruntime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenRCAutostartChecksRequestedService(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "rc-update"), []byte("#!/bin/sh\nprintf ' unrelated | default\\n agentdock | boot\\n agentdock-cloudflared | default\\n'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	if linuxServiceEnabled(t.Context(), "openrc", "agentdock") {
		t.Fatal("service in another runlevel reported enabled")
	}
	if !linuxServiceEnabled(t.Context(), "openrc", "agentdock-cloudflared") {
		t.Fatal("enabled tunnel service not found")
	}
	if linuxServiceEnabled(t.Context(), "openrc", "missing") {
		t.Fatal("unrelated service reported enabled")
	}
}

func TestLinuxTunnelAutostartRejectsMissingServiceManager(t *testing.T) {
	if err := platformTunnelServiceSetEnabled(t.Context(), unixRuntimeManifest{ServiceManager: "none"}, true); err == nil {
		t.Fatal("missing service manager accepted")
	}
}

func TestNamedTunnelOriginRejectsPathsBeforeStoppingService(t *testing.T) {
	root := t.TempDir()
	envPath := filepath.Join(root, "agentdock.env")
	original := []byte("AGENTDOCK_AUTH_TOKEN=stable\n")
	if err := os.WriteFile(envPath, original, 0600); err != nil {
		t.Fatal(err)
	}
	manifest := unixRuntimeManifest{ServiceManager: "none", AgentDockBinary: "/unused/agentdock", CloudflaredBinary: "/unused/cloudflared", EnvironmentFile: envPath, TunnelEnvironment: filepath.Join(root, "cloudflared.env")}
	data, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(root, "desktop-runtime.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	err := platformConfigureTunnel(t.Context(), TunnelConfigureRequest{RuntimeRoot: root, Mode: "named", ServerURL: "https://example.com/path"})
	if err == nil || !strings.Contains(err.Error(), "HTTPS Origin") {
		t.Fatalf("configuration was not validated before lifecycle actions: %v", err)
	}
	got, err := os.ReadFile(envPath)
	if err != nil || string(got) != string(original) {
		t.Fatalf("config=%q err=%v", got, err)
	}
}

func TestTunnelConfigurationFailureRestoresFilesAndModes(t *testing.T) {
	root := t.TempDir()
	envPath := filepath.Join(root, "agentdock.env")
	tunnelPath := filepath.Join(root, "cloudflared.env")
	original := []byte("AGENTDOCK_AUTH_TOKEN=original\n")
	if err := os.WriteFile(envPath, original, 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tunnelPath, []byte("AGENTDOCK_TUNNEL_MODE=none\n"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := unixRuntimeManifest{ServiceManager: "none", AgentDockBinary: "/unused/agentdock", EnvironmentFile: envPath, TunnelEnvironment: tunnelPath}
	data, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(root, "desktop-runtime.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	finish, err := beginTunnelConfiguration(context.Background(), manifest, root, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(envPath, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	tokenPath := filepath.Join(root, "cloudflare-tunnel-token")
	if err := os.WriteFile(tokenPath, []byte("temporary"), 0600); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("injected write failure")
	if err := finish(injected); !errors.Is(err, injected) {
		t.Fatalf("original error lost: %v", err)
	}
	got, err := os.ReadFile(envPath)
	if err != nil || string(got) != string(original) {
		t.Fatalf("restored=%q err=%v", got, err)
	}
	info, err := os.Stat(envPath)
	if err != nil || info.Mode().Perm() != 0640 {
		t.Fatalf("mode=%v err=%v", info, err)
	}
	if _, err := os.Stat(tokenPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new token was not rolled back: %v", err)
	}
}

func TestNamedTunnelOriginRequiresRootOrigin(t *testing.T) {
	for _, value := range []string{"https://example.com/path", "https://example.com?", "https://user@example.com", "http://example.com"} {
		if _, err := normalizeHTTPSOrigin(value); err == nil {
			t.Fatalf("accepted invalid origin %q", value)
		}
	}
	if got, err := normalizeHTTPSOrigin("https://example.com/"); err != nil || got != "https://example.com" {
		t.Fatalf("origin=%q err=%v", got, err)
	}
}

func TestExplicitTunnelTokenFileCannotFallBackToPreviousTunnel(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "cloudflare-tunnel-token"), []byte("previous-token"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := configuredTunnelToken(root, filepath.Join(root, "missing-token")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing explicit token fell back: %v", err)
	}
	if got, err := configuredTunnelToken(root, ""); err != nil || got != "previous-token" {
		t.Fatalf("stored token=%q err=%v", got, err)
	}
}

func TestConfigureTunnelFailureRestoresServiceStates(t *testing.T) {
	for _, initiallyRunning := range []bool{false, true} {
		t.Run(fmt.Sprint(initiallyRunning), func(t *testing.T) {
			root := t.TempDir()
			health := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
			defer health.Close()
			port := health.URL[strings.LastIndex(health.URL, ":")+1:]
			envPath := filepath.Join(root, "agentdock.env")
			original := []byte("AGENTDOCK_HOST=127.0.0.1\nAGENTDOCK_PORT=" + port + "\nAGENTDOCK_AUTH_TOKEN=stable\n")
			if err := os.WriteFile(envPath, original, 0600); err != nil {
				t.Fatal(err)
			}
			tunnelPath := filepath.Join(root, "cloudflared.env")
			originalTunnel := []byte("AGENTDOCK_TUNNEL_MODE=none\n")
			if err := os.WriteFile(tunnelPath, originalTunnel, 0600); err != nil {
				t.Fatal(err)
			}
			tokenPath := filepath.Join(root, "incoming-token")
			if err := os.WriteFile(tokenPath, []byte("test-token"), 0600); err != nil {
				t.Fatal(err)
			}
			manifest := unixRuntimeManifest{ServiceManager: "systemd", ServiceName: "core", TunnelServiceName: "tunnel", AgentDockBinary: "/unused/agentdock", CloudflaredBinary: "/unused/cloudflared", EnvironmentFile: envPath, TunnelEnvironment: tunnelPath}
			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "desktop-runtime.json"), data, 0600); err != nil {
				t.Fatal(err)
			}
			state := filepath.Join(root, "service-state")
			if err := os.Mkdir(state, 0700); err != nil {
				t.Fatal(err)
			}
			script := `#!/bin/sh
case "$1" in
 is-active) test -f "$SERVICE_STATE/$3" ;;
 is-enabled) exit 1 ;;
 stop) rm -f "$SERVICE_STATE/$2" ;;
 restart) touch "$SERVICE_STATE/$2" ;;
 start) exit 1 ;;
 *) exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(root, "systemctl"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", root+":"+os.Getenv("PATH"))
			t.Setenv("SERVICE_STATE", state)
			if initiallyRunning {
				for _, name := range []string{"core", "tunnel"} {
					if err := os.WriteFile(filepath.Join(state, name), nil, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			err = platformConfigureTunnel(t.Context(), TunnelConfigureRequest{RuntimeRoot: root, Mode: "named", ServerURL: "https://new.example.com", TokenFile: tokenPath})
			if err == nil {
				t.Fatal("tunnel start failure ignored")
			}
			for _, service := range []string{"core", "tunnel"} {
				_, err := os.Stat(filepath.Join(state, service))
				if initiallyRunning && err != nil {
					t.Fatalf("previously running service %s was not restored: %v", service, err)
				}
				if !initiallyRunning && !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("previously stopped service %s was left running: %v", service, err)
				}
			}

			for path, want := range map[string][]byte{envPath: original, tunnelPath: originalTunnel} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != string(want) {
					t.Fatalf("configuration restoration failed for %s: %v", path, err)
				}
			}

		})
	}
}
