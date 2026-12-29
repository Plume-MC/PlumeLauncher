package content

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListWorlds scans saves/ for world folders, reporting size and whether
// the folder looks like a world (has level.dat).
func (m *Manager) ListWorlds(instanceID string) ([]World, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	savesPath, err := resolveUnderGameDir(gameDir, "saves")
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadDir(savesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []World{}, nil
		}
		return nil, err
	}

	worlds := make([]World, 0, len(raw))
	for _, e := range raw {
		if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		dir := filepath.Join(savesPath, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		modTime := info.ModTime()
		hasLevel := false
		if li, err := os.Stat(filepath.Join(dir, "level.dat")); err == nil && !li.IsDir() {
			hasLevel = true
			modTime = li.ModTime()
		}
		worlds = append(worlds, World{
			Name:        e.Name(),
			SizeBytes:   dirSizeBytes(dir),
			ModTime:     modTime,
			HasLevelDat: hasLevel,
		})
	}
	sort.Slice(worlds, func(i, j int) bool {
		return strings.ToLower(worlds[i].Name) < strings.ToLower(worlds[j].Name)
	})
	return worlds, nil
}

func dirSizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
