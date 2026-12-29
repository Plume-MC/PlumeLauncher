package content

import (
	"os"

	"plumelauncher/internal/platform"
)

func (m *Manager) screenshotPath(instanceID, name string) (string, error) {
	if err := validateEntryName(name); err != nil {
		return "", err
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return "", err
	}
	return resolveUnderGameDir(gameDir, "screenshots/"+name)
}

// RemoveScreenshot permanently deletes one screenshot file.
func (m *Manager) RemoveScreenshot(instanceID, name string) error {
	path, err := m.screenshotPath(instanceID, name)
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
	if info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrValidation
	}
	return os.Remove(path)
}

// OpenScreenshot opens one screenshot in the OS image viewer.
func (m *Manager) OpenScreenshot(instanceID, name string) error {
	path, err := m.screenshotPath(instanceID, name)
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
	if info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrValidation
	}
	return platform.OpenFile(path)
}
