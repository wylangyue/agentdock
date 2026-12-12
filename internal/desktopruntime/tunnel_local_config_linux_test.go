//go:build linux

package desktopruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedTunnelLaunchPreservesLocalConfiguration(t *testing.T) {
	root := t.TempDir()
	argsPath := filepath.Join(root, "arguments")
	tokenPath := filepath.Join(root, "token")
	binary := filepath.Join(root, "cloudflared")
	script := `#!/bin/sh
printf '%s\n' "$@" > "$ARGUMENTS_FILE"
printf '%s' "${TUNNEL_TOKEN-}" > "$TOKEN_FILE"
`
	if err := os.WriteFile(binary, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(root, "cloudflared.yml")
	if err := os.WriteFile(localConfig, []byte("tunnel: existing-tunnel\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "cloudflared.env"), []byte("AGENTDOCK_TUNNEL_MODE=named\nAGENTDOCK_TUNNEL_CONFIG=cloudflared.yml\n"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := unixRuntimeManifest{ServiceManager: "systemd", AgentDockBinary: "/unused/agentdock", CloudflaredBinary: binary, EnvironmentFile: filepath.Join(root, "agentdock.env"), TunnelEnvironment: filepath.Join(root, "cloudflared.env")}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "desktop-runtime.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARGUMENTS_FILE", argsPath)
	t.Setenv("TOKEN_FILE", tokenPath)
	t.Setenv("TUNNEL_TOKEN", "unrelated-parent-token")
	err = platformLaunchTunnel(t.Context(), root)
	if err == nil || !strings.Contains(err.Error(), "意外退出") {
		t.Fatalf("unexpected exit result: %v", err)
	}
	args, err := os.ReadFile(argsPath)
	want := "--config\n" + localConfig + "\ntunnel\n--no-autoupdate\nrun\n"
	if err != nil || string(args) != want {
		t.Fatalf("arguments=%q err=%v", args, err)
	}
	token, err := os.ReadFile(tokenPath)
	if err != nil || len(token) != 0 {
		t.Fatal("local configuration inherited an unrelated tunnel token")
	}
}
