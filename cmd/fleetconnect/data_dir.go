package main

import (
	"errors"
	"fmt"
	"os"

	"fleet-connector/internal/acl"
)

// runSecureDataDir and runPurgeData are internal entry points for the
// installers, like install-config: the MSI runs secure-data-dir on every
// install, upgrade and repair, and purge-data on a full uninstall. Both act
// only on the fixed per-platform data directories (dataDirs), never on a
// path derived from FLEETCONNECT_CONFIG or another override, so neither can
// be pointed at an arbitrary directory.

func runSecureDataDir(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: fleetconnect secure-data-dir")
	}
	dirs := dataDirs()
	if len(dirs) == 0 {
		return errors.New("secure-data-dir is not supported on this platform")
	}
	for _, dir := range dirs {
		if err := acl.RestrictDir(dir); err != nil {
			return err
		}
	}
	return nil
}

// runPurgeData removes the data directories: config.yaml (with its
// authtoken), logs and the update marker. It doesn't revoke the credential
// in ngrok; decommissioning still needs that step (see the README).
func runPurgeData(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: fleetconnect purge-data")
	}
	dirs := dataDirs()
	if len(dirs) == 0 {
		return errors.New("purge-data is not supported on this platform")
	}
	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("remove %q: %w", dir, err)
		}
	}
	return nil
}
