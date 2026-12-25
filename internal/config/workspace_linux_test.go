package config

import (
	"os"
	"testing"
)

func TestPreserveWorkspaceMode(t *testing.T) {
	for _, tc := range []struct {
		flag string
		want os.FileMode
	}{{"1", 0750}, {"", 0700}} {
		t.Setenv("AGENTDOCK_PRESERVE_WORKSPACE_MODE", tc.flag)
		cfg := Config{AgentDockHome: t.TempDir(), AgentDockDefaultDir: t.TempDir()}
		for _, dir := range []string{cfg.AgentDockHome, cfg.AgentDockDefaultDir} {
			if err := os.Chmod(dir, 0750); err != nil {
				t.Fatal(err)
			}
		}
		if err := cfg.Normalize(); err != nil {
			t.Fatal(err)
		}
		for dir, want := range map[string]os.FileMode{cfg.AgentDockHome: 0700, cfg.AgentDockDefaultDir: tc.want} {
			info, err := os.Stat(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != want {
				t.Fatalf("%s permissions = %o, want %o", dir, got, want)
			}
		}
	}
}
