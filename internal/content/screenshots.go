package content

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListScreenshots scans the screenshots folder newest first. Files whose
// dimensions cannot be decoded are still listed with zero dimensions so
// they can be opened or removed by the user.
func (m *Manager) ListScreenshots(instanceID string) ([]Screenshot, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	dirPath, err := resolveUnderGameDir(gameDir, "screenshots")
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadDir(dirPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Screenshot{}, nil
		}
		return nil, err
	}

	shots := []Screenshot{}
	for _, e := range raw {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".png") && !strings.HasSuffix(lower, ".jpg") && !strings.HasSuffix(lower, ".jpeg") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		shot := Screenshot{Name: name, Size: info.Size(), ModTime: info.ModTime()}
		f, err := os.Open(filepath.Join(dirPath, name))
		if err == nil {
			if cfg, _, err := image.DecodeConfig(f); err == nil {
				shot.Width = cfg.Width
				shot.Height = cfg.Height
			}
			f.Close()
		}
		shots = append(shots, shot)
	}
	sort.Slice(shots, func(i, j int) bool {
		if !shots[i].ModTime.Equal(shots[j].ModTime) {
			return shots[i].ModTime.After(shots[j].ModTime)
		}
		return shots[i].Name < shots[j].Name
	})
	return shots, nil
}
