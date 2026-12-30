package content

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListContent scans one simple file-based kind (mods, resource packs, or
// shader packs) in an instance. A missing folder scans as empty. Symlinks
// are skipped so a linked file outside the instance is never operated on.
func (m *Manager) ListContent(instanceID string, kind Kind) ([]Entry, error) {
	dirName, ok := kind.dirName()
	if !ok {
		return nil, ErrValidation
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	dirPath, err := resolveUnderGameDir(gameDir, dirName)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadDir(dirPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Entry{}, nil
		}
		return nil, err
	}

	entries := make([]Entry, 0, len(raw))
	for _, e := range raw {
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		isDir := e.IsDir()
		if isDir && kind == KindMod {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		size := info.Size()
		if isDir {
			size = 0
		}
		name := e.Name()
		entry := Entry{
			Kind:     kind,
			Name:     displayName(name),
			FileName: name,
			Enabled:  !strings.HasSuffix(name, disabledSuffix),
			IsDir:    isDir,
			Size:     size,
			ModTime:  info.ModTime(),
			Valid:    true,
		}
		if kind == KindMod {
			inspectModJar(filepath.Join(dirPath, name), &entry)
		}
		entries = append(entries, entry)
	}
	if sidecarPath, err := m.sidecarPath(gameDir); err == nil {
		if records, err := loadSidecarRecords(sidecarPath); err == nil {
			for i := range entries {
				enrichEntry(&entries[i], records)
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		li, lj := strings.ToLower(entries[i].Name), strings.ToLower(entries[j].Name)
		if li != lj {
			return li < lj
		}
		return entries[i].FileName < entries[j].FileName
	})
	return entries, nil
}
