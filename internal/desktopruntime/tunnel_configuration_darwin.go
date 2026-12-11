//go:build darwin

package desktopruntime

import "context"

func beginTunnelConfiguration(context.Context, unixRuntimeManifest, string, string) (func(error) error, error) {
	return func(err error) error { return err }, nil
}

func lockTunnelConfiguration(context.Context, string) (func(), error) {
	return func() {}, nil
}
