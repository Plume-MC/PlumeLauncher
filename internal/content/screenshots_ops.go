package content

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"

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

// RevealScreenshot opens the folder containing one screenshot in the OS
// file manager.
func (m *Manager) RevealScreenshot(instanceID, name string) error {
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
	return platform.OpenFileManager(filepath.Dir(path))
}

// ScreenshotPNGBytes returns image data ready for the clipboard: PNG files
// pass through; JPEG and other decodable formats are converted to PNG.
func (m *Manager) ScreenshotPNGBytes(instanceID, name string) ([]byte, error) {
	data, err := m.ScreenshotBytes(instanceID, name)
	if err != nil {
		return nil, err
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return data, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrValidation
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ScreenshotBytesLimit bounds how much image data thumbnail loading reads.
const ScreenshotBytesLimit = 16 << 20

// ScreenshotBytes reads one screenshot file for in-app preview.
func (m *Manager) ScreenshotBytes(instanceID, name string) ([]byte, error) {
	path, err := m.screenshotPath(instanceID, name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrValidation
	}
	if info.Size() > ScreenshotBytesLimit {
		return nil, ErrValidation
	}
	return os.ReadFile(path)
}
