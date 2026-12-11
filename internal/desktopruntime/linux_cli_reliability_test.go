//go:build linux

package desktopruntime

import (
	"context"
	"encoding/json"
	"errors"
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
