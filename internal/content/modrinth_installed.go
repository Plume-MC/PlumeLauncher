package content

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"plumelauncher/internal/storage"
)

// InstalledRecord is one sidecar entry describing how a local file got
// there. The sidecar lives at .minecraft/.plume-content.json and is
// created lazily by Modrinth installs; its absence means no tracking.
type InstalledRecord struct {
	FileName      string `json:"fileName"`
	Kind          string `json:"kind"`
	World         string `json:"world,omitempty"`
	ProjectID     string `json:"projectId"`
	VersionID     string `json:"versionId"`
	VersionNumber string `json:"versionNumber,omitempty"`
	SHA1          string `json:"sha1,omitempty"`
	Source        string `json:"source"`
}

type installedSidecar struct {
	SchemaVersion int               `json:"schemaVersion"`
	Items         []InstalledRecord `json:"items"`
}

const sidecarName = ".plume-content.json"

func (m *Manager) sidecarPath(gameDir string) (string, error) {
	return resolveUnderGameDir(gameDir, sidecarName)
}

func loadSidecarRecords(path string) ([]InstalledRecord, error) {
	var doc installedSidecar
	if err := storage.ReadJSON(path, &doc); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []InstalledRecord{}, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if doc.Items == nil {
		return []InstalledRecord{}, nil
	}
	return doc.Items, nil
}

func saveSidecarRecords(path string, records []InstalledRecord) error {
	if records == nil {
		records = []InstalledRecord{}
	}
	return storage.WriteJSON(path, installedSidecar{
		SchemaVersion: storage.CurrentSchemaVersion,
		Items:         records,
	})
}

// InstalledRecords returns the sidecar records for an instance.
func (m *Manager) InstalledRecords(instanceID string) ([]InstalledRecord, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	path, err := m.sidecarPath(gameDir)
	if err != nil {
		return nil, err
	}
	return loadSidecarRecords(path)
}

func (m *Manager) recordInstalled(gameDir string, rec InstalledRecord) error {
	path, err := m.sidecarPath(gameDir)
	if err != nil {
		return err
	}
	records, err := loadSidecarRecords(path)
	if err != nil {
		return err
	}
	out := records[:0]
	for _, existing := range records {
		sameFile := existing.FileName == rec.FileName && existing.Kind == rec.Kind && existing.World == rec.World
		sameProject := existing.ProjectID == rec.ProjectID && existing.Kind == rec.Kind && existing.World == rec.World
		if sameFile || sameProject {
			continue
		}
		out = append(out, existing)
	}
	out = append(out, rec)
	return saveSidecarRecords(path, out)
}

func (m *Manager) pruneSidecar(gameDir, kind, world, fileName string) {
	path, err := m.sidecarPath(gameDir)
	if err != nil {
		return
	}
	records, err := loadSidecarRecords(path)
	if err != nil {
		return
	}
	out := records[:0]
	changed := false
	for _, rec := range records {
		if rec.Kind == kind && rec.World == world && rec.FileName == fileName {
			changed = true
			continue
		}
		out = append(out, rec)
	}
	if changed {
		_ = saveSidecarRecords(path, out)
	}
}

func (m *Manager) renameSidecar(gameDir, kind, world, oldName, newName string) {
	path, err := m.sidecarPath(gameDir)
	if err != nil {
		return
	}
	records, err := loadSidecarRecords(path)
	if err != nil {
		return
	}
	changed := false
	for i := range records {
		if records[i].Kind == kind && records[i].World == world && records[i].FileName == oldName {
			records[i].FileName = newName
			changed = true
		}
	}
	if changed {
		_ = saveSidecarRecords(path, records)
	}
}

func enrichEntry(entry *Entry, records []InstalledRecord) {
	for _, rec := range records {
		if rec.Kind != string(entry.Kind) || rec.World != entry.World {
			continue
		}
		if rec.FileName == entry.FileName || displayName(rec.FileName) == entry.Name {
			entry.ProjectID = rec.ProjectID
			entry.VersionID = rec.VersionID
			entry.Source = rec.Source
			return
		}
	}
}

// FindInstalledByProject returns the sidecar record for a project, if any.
func (m *Manager) FindInstalledByProject(instanceID, projectID string) (InstalledRecord, bool) {
	records, err := m.InstalledRecords(instanceID)
	if err != nil {
		return InstalledRecord{}, false
	}
	for _, rec := range records {
		if rec.ProjectID == projectID {
			return rec, true
		}
	}
	return InstalledRecord{}, false
}

// FindInstalledByProjectInWorld returns the sidecar record for a project
// installed into one exact datapack world.
func (m *Manager) FindInstalledByProjectInWorld(instanceID, projectID, world string) (InstalledRecord, bool) {
	records, err := m.InstalledRecords(instanceID)
	if err != nil {
		return InstalledRecord{}, false
	}
	for _, rec := range records {
		if rec.ProjectID == projectID && rec.Kind == string(KindDatapack) && rec.World == world {
			return rec, true
		}
	}
	return InstalledRecord{}, false
}

const maxHashDetectBytes = 128 << 20

// DetectInstalledByHash maps local file names of one kind to the Modrinth
// versions their SHA-1 hashes resolve to. It is the fallback for files
// placed manually (no sidecar record).
func (m *Manager) DetectInstalledByHash(ctx context.Context, instanceID string, kind Kind) (map[string]Version, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, err
	}
	dirName, ok := kind.dirName()
	if !ok {
		return nil, ErrValidation
	}
	dirPath, err := resolveUnderGameDir(gameDir, dirName)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadDir(dirPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]Version{}, nil
		}
		return nil, err
	}

	hashToFile := map[string]string{}
	var hashes []string
	for _, e := range raw {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() > maxHashDetectBytes {
			continue
		}
		sum, err := fileSHA1(filepath.Join(dirPath, e.Name()))
		if err != nil {
			continue
		}
		if _, seen := hashToFile[sum]; !seen {
			hashToFile[sum] = e.Name()
			hashes = append(hashes, sum)
		}
	}
	if len(hashes) == 0 {
		return map[string]Version{}, nil
	}

	byHash, err := m.modrinth().VersionsBySHA1(ctx, hashes)
	if err != nil {
		return nil, err
	}
	out := map[string]Version{}
	for hash, version := range byHash {
		if fileName, ok := hashToFile[hash]; ok {
			out[fileName] = version
		}
	}
	return out, nil
}

func fileSHA1(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
