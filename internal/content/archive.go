package content

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	maxArchiveEntries    = 10000
	maxArchiveTotalBytes = 2 << 30
	maxArchiveEntryBytes = 512 << 20
)

// validateArchivePath rejects any entry name that could escape the target
// directory when extracted.
func validateArchivePath(p string) error {
	if p == "" || strings.ContainsRune(p, 0) || strings.Contains(p, `\`) || strings.HasPrefix(p, "/") || path.IsAbs(p) {
		return ErrValidation
	}
	clean := path.Clean(p)
	if clean != p || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return ErrValidation
	}
	return nil
}

// openSafeZip validates every entry's name, type, size, and uniqueness
// before the caller reads any content.
func openSafeZip(zipPath string) (*zip.ReadCloser, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if len(zr.File) > maxArchiveEntries {
		zr.Close()
		return nil, ErrValidation
	}
	seen := make(map[string]struct{}, len(zr.File))
	var total uint64
	for _, f := range zr.File {
		name := strings.TrimSuffix(f.Name, "/")
		if name == "" {
			continue
		}
		if err := validateArchivePath(name); err != nil {
			zr.Close()
			return nil, err
		}
		if _, dup := seen[name]; dup {
			zr.Close()
			return nil, ErrValidation
		}
		seen[name] = struct{}{}
		mode := f.Mode()
		if mode&os.ModeSymlink != 0 || (mode&os.ModeType != 0 && !f.FileInfo().IsDir()) {
			zr.Close()
			return nil, ErrValidation
		}
		if f.UncompressedSize64 > maxArchiveEntryBytes || total+f.UncompressedSize64 > maxArchiveTotalBytes {
			zr.Close()
			return nil, ErrValidation
		}
		total += f.UncompressedSize64
	}
	return zr, nil
}

// extractZipFiles extracts the entries selected by keep into destDir.
// keep receives a validated entry name and returns the destination-relative
// slash path (or "" to skip). Every entry is validated before any write.
func extractZipFiles(ctx context.Context, zr *zip.ReadCloser, destDir string, keep func(name string) string) ([]string, error) {
	destAbs, err := filepath.Abs(destDir)
	if err != nil {
		return nil, err
	}
	type planEntry struct {
		file *zip.File
		rel  string
	}
	var plan []planEntry
	seen := map[string]struct{}{}
	var declared uint64
	for _, f := range zr.File {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(f.Name, "/")
		if name == "" || f.FileInfo().IsDir() {
			continue
		}
		mode := f.Mode()
		if mode&os.ModeSymlink != 0 || (mode&os.ModeType != 0 && !mode.IsRegular()) {
			return nil, ErrValidation
		}
		rel := keep(name)
		if rel == "" {
			continue
		}
		if err := validateArchivePath(rel); err != nil {
			return nil, err
		}
		if _, dup := seen[rel]; dup {
			return nil, ErrValidation
		}
		seen[rel] = struct{}{}
		if f.UncompressedSize64 > maxArchiveEntryBytes || declared+f.UncompressedSize64 > maxArchiveTotalBytes {
			return nil, ErrValidation
		}
		declared += f.UncompressedSize64
		plan = append(plan, planEntry{file: f, rel: rel})
	}
	if err := os.MkdirAll(destAbs, 0o755); err != nil {
		return nil, err
	}
	extracted := make([]string, 0, len(plan))
	for _, item := range plan {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		target := filepath.Join(destAbs, filepath.FromSlash(item.rel))
		relCheck, err := filepath.Rel(destAbs, target)
		if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
			return nil, ErrValidation
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		rc, err := item.file.Open()
		if err != nil {
			return nil, err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			rc.Close()
			return nil, err
		}
		written, copyErr := copyWithContext(ctx, out, rc)
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if written > maxArchiveEntryBytes {
			return nil, ErrValidation
		}
		extracted = append(extracted, item.rel)
	}
	return extracted, nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			m, writeErr := dst.Write(buf[:n])
			written += int64(m)
			if writeErr != nil {
				return written, writeErr
			}
			if m != n {
				return written, io.ErrShortWrite
			}
		}
		if readErr == io.EOF {
			return written, nil
		}
		if readErr != nil {
			return written, readErr
		}
	}
}

// writeZipAtomic builds a zip at a temporary path and renames it only after
// the archive closes cleanly, so a failed or cancelled export leaves no
// partial file at destPath.
func writeZipAtomic(ctx context.Context, destPath string, build func(context.Context, *zip.Writer) error) error {
	if destPath == "" {
		return ErrValidation
	}
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".plume-export-*.part")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpName)
		}
	}()
	zw := zip.NewWriter(tmp)
	buildErr := build(ctx, zw)
	closeErr := zw.Close()
	fileCloseErr := tmp.Close()
	if buildErr != nil {
		return buildErr
	}
	if closeErr != nil {
		return closeErr
	}
	if fileCloseErr != nil {
		return fileCloseErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, destPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// stagingDir creates a fresh directory under the data root's cache for
// validating and assembling an import before it becomes an instance.
func (m *Manager) stagingDir(label string) (string, error) {
	if m == nil || m.DataRoot == "" {
		return "", ErrValidation
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	base, err := securityResolve(m.DataRoot, "cache/import-staging")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, label+"-"+hex.EncodeToString(nonce[:]))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func hashFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
