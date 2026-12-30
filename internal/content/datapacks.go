package content

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListDatapacks scans saves/<world>/datapacks for every world in the
// instance and validates each datapack's pack.mcmeta.
func (m *Manager) ListDatapacks(instanceID string) ([]Entry, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	savesPath, err := resolveUnderGameDir(gameDir, "saves")
	if err != nil {
		return nil, err
	}
	worlds, err := os.ReadDir(savesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Entry{}, nil
		}
		return nil, err
	}

	entries := []Entry{}
	for _, w := range worlds {
		if !w.IsDir() || w.Type()&os.ModeSymlink != 0 {
			continue
		}
		dpDir, err := resolveUnderGameDir(gameDir, "saves/"+w.Name()+"/datapacks")
		if err != nil {
			continue
		}
		raw, err := os.ReadDir(dpDir)
		if err != nil {
			continue
		}
		for _, e := range raw {
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			name := e.Name()
			size := info.Size()
			if e.IsDir() {
				size = 0
			}
			entry := Entry{
				Kind:     KindDatapack,
				Name:     displayName(name),
				FileName: name,
				World:    w.Name(),
				Enabled:  !strings.HasSuffix(name, disabledSuffix),
				IsDir:    e.IsDir(),
				Size:     size,
				ModTime:  info.ModTime(),
			}
			validateDatapack(filepath.Join(dpDir, name), e.IsDir(), &entry)
			entries = append(entries, entry)
		}
	}
	if sidecarPath, err := m.sidecarPath(gameDir); err == nil {
		if records, err := loadSidecarRecords(sidecarPath); err == nil {
			for i := range entries {
				enrichEntry(&entries[i], records)
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].World != entries[j].World {
			return entries[i].World < entries[j].World
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

func validateDatapack(path string, isDir bool, entry *Entry) {
	var data []byte
	if isDir {
		raw, err := os.ReadFile(filepath.Join(path, "pack.mcmeta"))
		if err != nil {
			entry.Issue = "missing pack.mcmeta"
			return
		}
		data = raw
	} else {
		zr, err := zip.OpenReader(path)
		if err != nil {
			entry.Issue = "unreadable zip"
			return
		}
		defer zr.Close()
		raw, ok := readZipEntry(&zr.Reader, "pack.mcmeta")
		if !ok {
			entry.Issue = "missing pack.mcmeta"
			return
		}
		data = raw
	}

	var meta struct {
		Pack struct {
			PackFormat int `json:"pack_format"`
		} `json:"pack"`
	}
	if json.Unmarshal(data, &meta) != nil || meta.Pack.PackFormat == 0 {
		entry.Issue = "invalid pack.mcmeta"
		return
	}
	entry.PackFormat = meta.Pack.PackFormat
	entry.Valid = true
}
