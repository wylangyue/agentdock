//go:build linux || darwin

package config

import (
	"os"
	"testing"
)

func TestWorkspacePermissions(t *testing.T) {
	for _, preserve := range []string{"", "true"} {
		t.Run("preserve="+preserve, func(t *testing.T) {
			home, workspace := t.TempDir(), t.TempDir()
			for _, path := range []string{home, workspace} {
				if err := os.Chmod(path, 0750); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("AGENTDOCK_HOME", home)
			t.Setenv("AGENTDOCK_DEFAULT_DIR", workspace)
			t.Setenv("AGENTDOCK_PRESERVE_WORKSPACE_PERMISSIONS", preserve)
			cfg, err := FromEnv()
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Normalize(); err != nil {
				t.Fatal(err)
			}
			want := os.FileMode(0700)
			if preserve == "true" {
				want = 0750
			}
			for path, mode := range map[string]os.FileMode{home: 0700, workspace: want} {
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if info.Mode().Perm() != mode {
					t.Errorf("%s: got %o, want %o", path, info.Mode().Perm(), mode)
				}
			}
		})
	}
}
