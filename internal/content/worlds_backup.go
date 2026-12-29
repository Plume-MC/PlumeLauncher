package content

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// backupDirFor returns (creating if needed) the per-instance world
// backup directory under the data root.
func (m *Manager) backupDirFor(instanceID string) (string, error) {
	if err := validateEntryName(instanceID); err != nil {
		return "", err
	}
	rel := "backups/worlds/" + instanceID
	resolved, err := securityResolve(m.DataRoot, rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(resolved, 0o755); err != nil {
		return "", err
	}
	return resolved, nil
}

func securityResolve(root, relSlash string) (string, error) {
	if root == "" || relSlash == "" {
		return "", ErrValidation
	}
	return resolveUnderGameDir(root, relSlash)
}

// BackupWorld compresses one world into the instance backup folder and
// returns the archive file name. The archive is written to a .part file
// and atomically renamed, so a cancelled backup never looks complete.
func (m *Manager) BackupWorld(ctx context.Context, instanceID, world string) (string, error) {
	if err := validateEntryName(world); err != nil {
		return "", err
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return "", err
	}
	worldPath, err := resolveUnderGameDir(gameDir, "saves/"+world)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(worldPath); err != nil || !info.IsDir() {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", ErrValidation
	}

	type fileToZip struct {
		abs string
		rel string
	}
	var files []fileToZip
	err = filepath.WalkDir(worldPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(worldPath, path)
		if err != nil {
			return err
		}
		files = append(files, fileToZip{abs: path, rel: filepath.ToSlash(rel)})
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })

	backupDir, err := m.backupDirFor(instanceID)
	if err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	finalName := fmt.Sprintf("%s-%s.zip", world, stamp)
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(backupDir, finalName)); os.IsNotExist(err) {
			break
		}
		finalName = fmt.Sprintf("%s-%s-%d.zip", world, stamp, i)
	}
	partPath := filepath.Join(backupDir, "."+finalName+".part")
	finalPath := filepath.Join(backupDir, finalName)

	part, err := os.Create(partPath)
	if err != nil {
		return "", err
	}
	cleanup := func() {
		part.Close()
		os.Remove(partPath)
	}
	zw := zip.NewWriter(part)
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			zw.Close()
			cleanup()
			return "", err
		}
		info, err := os.Stat(f.abs)
		if err != nil {
			zw.Close()
			cleanup()
			return "", err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			zw.Close()
			cleanup()
			return "", err
		}
		header.Name = f.rel
		header.Method = zip.Deflate
		w, err := zw.CreateHeader(header)
		if err != nil {
			zw.Close()
			cleanup()
			return "", err
		}
		src, err := os.Open(f.abs)
		if err != nil {
			zw.Close()
			cleanup()
			return "", err
		}
		_, copyErr := io.Copy(w, src)
		src.Close()
		if copyErr != nil {
			zw.Close()
			cleanup()
			return "", copyErr
		}
	}
	if err := zw.Close(); err != nil {
		cleanup()
		return "", err
	}
	if err := part.Sync(); err != nil {
		cleanup()
		return "", err
	}
	if err := part.Close(); err != nil {
		os.Remove(partPath)
		return "", err
	}
	if err := os.Rename(partPath, finalPath); err != nil {
		os.Remove(partPath)
		return "", err
	}
	return finalName, nil
}

// ListWorldBackups lists backup archive file names for one instance.
func (m *Manager) ListWorldBackups(instanceID string) ([]string, error) {
	dir, err := m.backupDirFor(instanceID)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	names := []string{}
	for _, e := range raw {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}
