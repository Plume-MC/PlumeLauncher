package content

import (
	"context"
	"os"
	"strings"
)

// ImportMRPack installs a local .mrpack as a new instance using the same
// index validation and resolver path as Modrinth modpack installs.
func (m *Manager) ImportMRPack(ctx context.Context, sourcePath, nameOverride string, progress DownloadProgressFunc) (ImportResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return ImportResult{}, ErrValidation
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return ImportResult{}, ErrNotFound
		}
		return ImportResult{}, err
	}
	if info.IsDir() {
		return ImportResult{}, ErrValidation
	}
	zr, err := openSafeZip(sourcePath)
	if err != nil {
		return ImportResult{}, err
	}
	idx, err := readModpackIndexFromArchive(zr)
	zr.Close()
	if err != nil {
		return ImportResult{}, err
	}
	res, err := m.installModpackIndex(ctx, sourcePath, idx, strings.TrimSpace(nameOverride), nil, progress, 0)
	if err != nil {
		return ImportResult{}, err
	}
	return ImportResult{InstanceID: res.InstanceID, InstanceName: res.InstanceName}, nil
}
