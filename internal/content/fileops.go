package content

import (
	"os"
	"path/filepath"
	"strings"
)

// findActualName resolves a display or actual file name to the on-disk
// name inside dirAbs, accepting the ".disabled" variant either way.
func findActualName(dirAbs, name string) (string, error) {
	if err := validateEntryName(name); err != nil {
		return "", err
	}
	candidates := []string{name}
	if strings.HasSuffix(name, disabledSuffix) {
		candidates = append(candidates, displayName(name))
	} else {
		candidates = append(candidates, name+disabledSuffix)
	}
	for _, c := range candidates {
		if _, err := os.Lstat(filepath.Join(dirAbs, c)); err == nil {
			return c, nil
		}
	}
	return "", ErrNotFound
}

func renameEntry(gameDir, dirAbs, relDirSlash, actual string, enabled bool) error {
	display := displayName(actual)
	target := display
	if !enabled {
		target = display + disabledSuffix
	}
	if actual == target {
		return nil
	}
	resolvedTarget, err := resolveUnderGameDir(gameDir, relDirSlash+"/"+target)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(resolvedTarget); err == nil {
		return ErrConflict
	}
	return os.Rename(filepath.Join(dirAbs, actual), resolvedTarget)
}

func removeEntryPath(path string, isDir bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return err
	}
	if info.IsDir() {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}

// SetContentEnabled enables or disables a mod/resource pack/shader pack
// by renaming the file to or from the ".disabled" suffix.
func (m *Manager) SetContentEnabled(instanceID string, kind Kind, name string, enabled bool) error {
	dirName, ok := kind.dirName()
	if !ok {
		return ErrValidation
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return err
	}
	dirAbs, err := resolveUnderGameDir(gameDir, dirName)
	if err != nil {
		return err
	}
	actual, err := findActualName(dirAbs, name)
	if err != nil {
		return err
	}
	return renameEntry(gameDir, dirAbs, dirName, actual, enabled)
}

// RemoveContent permanently removes one mod/resource pack/shader pack file.
func (m *Manager) RemoveContent(instanceID string, kind Kind, name string) error {
	dirName, ok := kind.dirName()
	if !ok {
		return ErrValidation
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return err
	}
	dirAbs, err := resolveUnderGameDir(gameDir, dirName)
	if err != nil {
		return err
	}
	actual, err := findActualName(dirAbs, name)
	if err != nil {
		return err
	}
	path, err := resolveUnderGameDir(gameDir, dirName+"/"+actual)
	if err != nil {
		return err
	}
	return removeEntryPath(path, false)
}

func (m *Manager) datapackDir(gameDir, world string) (string, string, error) {
	if err := validateEntryName(world); err != nil {
		return "", "", err
	}
	rel := "saves/" + world + "/datapacks"
	abs, err := resolveUnderGameDir(gameDir, rel)
	return abs, rel, err
}

// SetDatapackEnabled enables or disables one datapack in one world.
func (m *Manager) SetDatapackEnabled(instanceID, world, name string, enabled bool) error {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return err
	}
	dirAbs, rel, err := m.datapackDir(gameDir, world)
	if err != nil {
		return err
	}
	actual, err := findActualName(dirAbs, name)
	if err != nil {
		return err
	}
	return renameEntry(gameDir, dirAbs, rel, actual, enabled)
}

// RemoveDatapack permanently removes one datapack from one world.
func (m *Manager) RemoveDatapack(instanceID, world, name string) error {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return err
	}
	dirAbs, rel, err := m.datapackDir(gameDir, world)
	if err != nil {
		return err
	}
	actual, err := findActualName(dirAbs, name)
	if err != nil {
		return err
	}
	path, err := resolveUnderGameDir(gameDir, rel+"/"+actual)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return err
	}
	return removeEntryPath(path, info.IsDir())
}
