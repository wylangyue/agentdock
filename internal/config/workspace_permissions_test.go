//go:build linux || darwin

package config

import (
	"os"
	"testing"
)

func TestWorkspacePermissions(t *testing.T) {
	for _, tc := range []struct {
		mode, permissions string
		want              os.FileMode
	}{
		{"", "", 0700},
		{"", "true", 0750},
		{"1", "false", 0750},
		{"0", "true", 0750},
		{"0", "false", 0700},
	} {
		t.Run("mode="+tc.mode+"/permissions="+tc.permissions, func(t *testing.T) {
			t.Setenv("AGENTDOCK_PRESERVE_WORKSPACE_MODE", tc.mode)
			home, workspace := t.TempDir(), t.TempDir()
			for _, path := range []string{home, workspace} {
				if err := os.Chmod(path, 0750); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("AGENTDOCK_HOME", home)
			t.Setenv("AGENTDOCK_DEFAULT_DIR", workspace)
			t.Setenv("AGENTDOCK_PRESERVE_WORKSPACE_PERMISSIONS", tc.permissions)
			cfg, err := FromEnv()
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Normalize(); err != nil {
				t.Fatal(err)
			}
			for path, mode := range map[string]os.FileMode{home: 0700, workspace: tc.want} {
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
