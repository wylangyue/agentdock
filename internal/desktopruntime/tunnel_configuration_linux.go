//go:build linux

package desktopruntime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/uvwt/agentdock/internal/fs/atomicfile"
	"github.com/uvwt/agentdock/internal/fs/filelock"
)

type tunnelConfigBackup struct {
	path   string
	data   []byte
	mode   os.FileMode
	exists bool
}

// Linux CLI configuration owns both configuration files and service transitions.
// Retain the previous configuration until all writes and restarts have succeeded.
func beginTunnelConfiguration(ctx context.Context, manifest unixRuntimeManifest, root, runtimeRoot string) (func(error) error, error) {

	var backups []tunnelConfigBackup
	for _, path := range []string{manifest.EnvironmentFile, manifest.TunnelEnvironment, filepath.Join(root, "named-server-url.txt"), filepath.Join(root, "cloudflare-tunnel-token"), filepath.Join(root, "quick-tunnel-url.txt")} {
		backup := tunnelConfigBackup{path: path}
		info, err := os.Stat(path)
		if err == nil {
			if !info.Mode().IsRegular() || info.Size() > 4<<20 {
				return nil, fmt.Errorf("Tunnel 配置不是有效的小型文件: %s", path)
			}
			backup.data, err = os.ReadFile(path)
			backup.mode = info.Mode().Perm()
			backup.exists = true
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		backups = append(backups, backup)
	}
	coreRunning := linuxServiceActive(ctx, linuxServiceManager(manifest), manifest.ServiceName)
	tunnelRunning := tunnelServiceActive(ctx, manifest)
	return func(cause error) error {
		if cause == nil {
			return nil
		}
		var recoveryErrors []error
		recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		// Stop the new Tunnel before restoring files it may still be updating.
		if tunnelServiceActive(recoveryCtx, manifest) {
			if err := tunnelServiceAction(recoveryCtx, manifest, "stop"); err != nil {
				return errors.Join(cause, fmt.Errorf("停止失败的 Tunnel 配置: %w", err))
			}
		}
		if !coreRunning && linuxServiceActive(recoveryCtx, linuxServiceManager(manifest), manifest.ServiceName) {
			if err := linuxServiceAction(recoveryCtx, linuxServiceManager(manifest), manifest.ServiceName, "stop"); err != nil {
				return errors.Join(cause, fmt.Errorf("恢复 Core 停止状态: %w", err))
			}
		}

		for _, backup := range backups {
			var err error
			if backup.exists {
				err = atomicfile.Write(backup.path, backup.data, backup.mode)
			} else {
				err = os.Remove(backup.path)
				if errors.Is(err, os.ErrNotExist) {
					err = nil
				}
			}
			if err != nil {
				recoveryErrors = append(recoveryErrors, fmt.Errorf("恢复 Tunnel 配置 %s: %w", backup.path, err))
			}
		}
		// A failed restoration must not launch services with a mixed configuration.
		if len(recoveryErrors) == 0 {
			if coreRunning {
				if err := platformServiceAction(recoveryCtx, runtimeRoot, "restart"); err != nil {
					recoveryErrors = append(recoveryErrors, err)
				}
			}
			if tunnelRunning {
				if err := verifiedTunnelServiceAction(recoveryCtx, manifest, "restart"); err != nil {
					recoveryErrors = append(recoveryErrors, err)
				}
			}
		}
		return errors.Join(append([]error{cause}, recoveryErrors...)...)
	}, nil
}

func lockTunnelConfiguration(ctx context.Context, root string) (func(), error) {
	return filelock.Acquire(ctx, filepath.Join(root, ".tunnel-configuration.lock"))
}
