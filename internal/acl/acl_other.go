//go:build !windows

package acl

import (
	"fmt"
	"os"
)

// RestrictDir creates path if needed and limits it to its owner (0700).
// On Linux the service runs as root and its installers run as root, so
// this keeps other local users out of the directory, the same intent as
// the Windows ACL.
func RestrictDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create %q: %w", path, err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		return fmt.Errorf("restrict %q: %w", path, err)
	}
	return nil
}
