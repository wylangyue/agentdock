//go:build linux

package desktopruntime

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQuickTunnelScannerFailureReapsChildAndWithdrawsOldReadiness(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "fake-cloudflared")
	script := "#!/bin/sh\nhead -c 1100000 /dev/zero | tr '\\000' x\nprintf '\\n'\nexec sleep 30\n"
	if err := os.WriteFile(binary, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(root, "quick-tunnel-url.txt")
	if err := os.WriteFile(ready, []byte("https://stale.trycloudflare.com"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	started := time.Now()
	err := runQuickTunnel(ctx, unixRuntimeManifest{CloudflaredBinary: binary}, root, root, "http://127.0.0.1:8765", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "token too long") {
		t.Fatalf("scanner failure=%v", err)
	}
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("child cleanup took %s", elapsed)
	}
	if _, err := os.Stat(ready); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale readiness survived: %v", err)
	}
}

func TestQuickTunnelUnexpectedSuccessfulExitIsReportedAsFailure(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "fake-cloudflared")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}
	err := runQuickTunnel(t.Context(), unixRuntimeManifest{CloudflaredBinary: binary}, root, root, "http://127.0.0.1:8765", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "意外退出") {
		t.Fatalf("unexpected exit reported success: %v", err)
	}
}
