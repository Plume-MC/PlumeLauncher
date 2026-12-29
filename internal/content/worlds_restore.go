package content

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func extractZip(ctx context.Context, zipPath, destDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	destAbs, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := filepath.ToSlash(f.Name)
		clean := strings.TrimSuffix(name, "/")
		if clean == "" || clean == "." {
			continue
		}
		if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") || clean == ".." || strings.Contains(clean, "/../") {
			return ErrValidation
		}
		target := filepath.Join(destAbs, filepath.FromSlash(clean))
		rel, err := filepath.Rel(destAbs, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return ErrValidation
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode()
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func copyDir(ctx context.Context, src, dest string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

// normalizeWorldStaging lifts a single top-level folder's contents into
// the staging root when level.dat sits one level down, and reports
// whether the staging root now looks like a world.
func normalizeWorldStaging(staging string) (bool, error) {
	if info, err := os.Stat(filepath.Join(staging, "level.dat")); err == nil && !info.IsDir() {
		return true, nil
	}
	raw, err := os.ReadDir(staging)
	if err != nil {
		return false, err
	}
	var inner string
	for _, e := range raw {
		if !e.IsDir() {
			continue
		}
		if info, err := os.Stat(filepath.Join(staging, e.Name(), "level.dat")); err == nil && !info.IsDir() {
			if inner != "" {
				return false, nil
			}
			inner = filepath.Join(staging, e.Name())
		}
	}
	if inner == "" {
		return false, nil
	}
	items, err := os.ReadDir(inner)
	if err != nil {
		return false, err
	}
	for _, item := range items {
		target := filepath.Join(staging, item.Name())
		if _, err := os.Lstat(target); err == nil {
			return false, ErrConflict
		}
		if err := os.Rename(filepath.Join(inner, item.Name()), target); err != nil {
			return false, err
		}
	}
	if err := os.Remove(inner); err != nil {
		return false, err
	}
	return true, nil
}

func (m *Manager) worldStagingDir(gameDir, label string) (string, error) {
	savesPath, err := resolveUnderGameDir(gameDir, "saves")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(savesPath, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf(".plume-%s-%d", label, time.Now().UnixNano())
	staging, err := resolveUnderGameDir(gameDir, "saves/"+name)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return "", err
	}
	return staging, nil
}

func (m *Manager) commitWorldStaging(gameDir, staging, target string) error {
	if err := validateEntryName(target); err != nil {
		return err
	}
	targetPath, err := resolveUnderGameDir(gameDir, "saves/"+target)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(targetPath); err == nil {
		return ErrConflict
	}
	return os.Rename(staging, targetPath)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// worldNameFromBackup strips the backup timestamp suffix:
// <world>-20060102-150405.zip or <world>-20060102-150405-2.zip.
func worldNameFromBackup(archiveName string) string {
	base := strings.TrimSuffix(archiveName, ".zip")
	parts := strings.Split(base, "-")
	drop := 0
	n := len(parts)
	switch {
	case n >= 4 && isDigits(parts[n-1]) && len(parts[n-2]) == 6 && isDigits(parts[n-2]) && len(parts[n-3]) == 8 && isDigits(parts[n-3]):
		// <world>-<date>-<time>-<n> (collision suffix)
		drop = 3
	case n >= 3 && len(parts[n-1]) == 6 && isDigits(parts[n-1]) && len(parts[n-2]) == 8 && isDigits(parts[n-2]):
		// <world>-<date>-<time>
		drop = 2
	}
	if drop >= len(parts) {
		return base
	}
	return strings.Join(parts[:len(parts)-drop], "-")
}

// RestoreWorld extracts one backup archive as a new world folder. It
// refuses to overwrite an existing world of the same name.
func (m *Manager) RestoreWorld(ctx context.Context, instanceID, archiveName string) (string, error) {
	if err := validateEntryName(archiveName); err != nil {
		return "", err
	}
	backupDir, err := m.backupDirFor(instanceID)
	if err != nil {
		return "", err
	}
	archivePath := filepath.Join(backupDir, archiveName)
	if info, err := os.Stat(archivePath); err != nil || info.IsDir() {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", ErrValidation
	}
	target := worldNameFromBackup(archiveName)
	if err := validateEntryName(target); err != nil {
		return "", err
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(filepath.Join(gameDir, "saves", target)); err == nil {
		return "", ErrConflict
	}

	staging, err := m.worldStagingDir(gameDir, "restore")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)

	if err := extractZip(ctx, archivePath, staging); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", err
	}
	ok, err := normalizeWorldStaging(staging)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrValidation
	}
	if err := m.commitWorldStaging(gameDir, staging, target); err != nil {
		return "", err
	}
	return target, nil
}

// ImportWorld imports a world from a zip file or a folder path into a
// new world folder with the given target name.
func (m *Manager) ImportWorld(ctx context.Context, instanceID, sourcePath, targetName string) (string, error) {
	if err := validateEntryName(targetName); err != nil {
		return "", err
	}
	sourcePath, err := filepath.Abs(sourcePath)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNotFound
		}
		return "", err
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(filepath.Join(gameDir, "saves", targetName)); err == nil {
		return "", ErrConflict
	}

	staging, err := m.worldStagingDir(gameDir, "import")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)

	if info.IsDir() {
		if err := copyDir(ctx, sourcePath, staging); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", err
		}
	} else {
		if !strings.HasSuffix(strings.ToLower(sourcePath), ".zip") {
			return "", ErrValidation
		}
		if err := extractZip(ctx, sourcePath, staging); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", err
		}
	}
	ok, err := normalizeWorldStaging(staging)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrValidation
	}
	if err := m.commitWorldStaging(gameDir, staging, targetName); err != nil {
		return "", err
	}
	return targetName, nil
}
