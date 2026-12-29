//go:build !linux && !windows

package platform

import "fmt"

// OpenFile is unsupported on platforms without a desktop file handler.
func OpenFile(path string) error {
	return fmt.Errorf("open file %q: unsupported platform", path)
}
