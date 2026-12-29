package content

import (
	"context"
	"os"
)

// DeleteWorld backs the world up first and only then removes it. If the
// backup cannot be completed the world is left untouched. It returns the
// backup archive name that now holds the deleted world's data.
func (m *Manager) DeleteWorld(ctx context.Context, instanceID, name string) (string, error) {
	if err := validateEntryName(name); err != nil {
		return "", err
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return "", err
	}
	worldPath, err := resolveUnderGameDir(gameDir, "saves/"+name)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(worldPath); err != nil || !info.IsDir() {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", ErrValidation
	}

	archive, err := m.BackupWorld(ctx, instanceID, name)
	if err != nil {
		return "", err
	}
	if err := os.RemoveAll(worldPath); err != nil {
		return archive, err
	}
	return archive, nil
}
