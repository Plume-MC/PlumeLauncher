package content

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"

	"plumelauncher/internal/instances"
)

// ImportPlumeArchive validates a Plume archive end to end, extracts it to
// staging, and commits a new instance; any failure removes the instance.
func (m *Manager) ImportPlumeArchive(ctx context.Context, sourcePath, nameOverride string, progress DownloadProgressFunc) (ImportResult, error) {
	return m.importPlumeArchive(ctx, sourcePath, nameOverride, true, progress)
}

func (m *Manager) importPlumeArchive(ctx context.Context, sourcePath, nameOverride string, includeWorlds bool, progress DownloadProgressFunc) (ImportResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return ImportResult{}, ErrValidation
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return ImportResult{}, ErrNotFound
		}
		return ImportResult{}, err
	}
	if info.IsDir() {
		return ImportResult{}, ErrValidation
	}
	zr, err := openSafeZip(sourcePath)
	if err != nil {
		return ImportResult{}, err
	}
	defer zr.Close()
	manifest, err := readPlumeManifest(zr)
	if err != nil {
		return ImportResult{}, err
	}
	if err := verifyPlumeArchiveEntries(zr, manifest); err != nil {
		return ImportResult{}, err
	}

	staging, err := m.stagingDir("plume")
	if err != nil {
		return ImportResult{}, err
	}
	defer os.RemoveAll(staging)
	stageMinecraft := filepath.Join(staging, ".minecraft")
	_, err = extractZipFiles(ctx, zr, stageMinecraft, func(name string) string {
		if strings.HasPrefix(name, "payload/") {
			return strings.TrimPrefix(name, "payload/")
		}
		return ""
	})
	if err != nil {
		return ImportResult{}, err
	}
	for _, f := range manifest.Files {
		full, err := resolveUnderGameDir(stageMinecraft, f.Path)
		if err != nil {
			return ImportResult{}, err
		}
		stat, err := os.Lstat(full)
		if err != nil || !stat.Mode().IsRegular() || stat.Size() != f.Size {
			return ImportResult{}, ErrValidation
		}
		sum, err := hashFileSHA256(full)
		if err != nil || sum != f.SHA256 {
			return ImportResult{}, ErrValidation
		}
	}

	name := strings.TrimSpace(nameOverride)
	if name == "" {
		name = manifest.Instance.Name
	}
	loaderType := instances.LoaderType(manifest.Instance.Loader)
	inst, err := m.Instances.CreateWithLoaderVersion(name, manifest.Instance.GameVersion, loaderType, manifest.Instance.LoaderVersion)
	if err != nil {
		return ImportResult{}, ErrValidation
	}
	success := false
	defer func() {
		if !success {
			_ = m.Instances.Delete(inst.ID)
		}
	}()
	settings := instances.Settings{
		MinRamMB:      manifest.Settings.MinRamMB,
		MaxRamMB:      manifest.Settings.MaxRamMB,
		ResolutionW:   manifest.Settings.ResolutionW,
		ResolutionH:   manifest.Settings.ResolutionH,
		JVMArgs:       manifest.Settings.JVMArgs,
		WindowMode:    manifest.Settings.WindowMode,
		GPUPreference: manifest.Settings.GPUPreference,
	}
	if err := m.Instances.UpdateSettings(inst.ID, settings); err != nil {
		return ImportResult{}, err
	}
	gameDir, err := m.GameDir(inst.ID)
	if err != nil {
		return ImportResult{}, err
	}
	selected := make([]PlumeArchiveFile, 0, len(manifest.Files))
	for _, f := range manifest.Files {
		if !includeWorlds && (f.Role == "world" || f.Role == "datapack") {
			continue
		}
		selected = append(selected, f)
	}
	var total int64
	for _, f := range selected {
		total += f.Size
	}
	var done int64
	for _, f := range selected {
		if err := ctx.Err(); err != nil {
			return ImportResult{}, err
		}
		src, err := resolveUnderGameDir(stageMinecraft, f.Path)
		if err != nil {
			return ImportResult{}, err
		}
		dst, err := resolveUnderGameDir(gameDir, f.Path)
		if err != nil {
			return ImportResult{}, err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return ImportResult{}, err
		}
		in, err := os.Open(src)
		if err != nil {
			return ImportResult{}, err
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			in.Close()
			return ImportResult{}, err
		}
		n, copyErr := copyWithContext(ctx, out, in)
		closeErr := out.Close()
		in.Close()
		if copyErr != nil {
			return ImportResult{}, copyErr
		}
		if closeErr != nil {
			return ImportResult{}, closeErr
		}
		if n != f.Size {
			return ImportResult{}, ErrValidation
		}
		done += n
		if progress != nil {
			progress(done, total)
		}
	}
	success = true
	return ImportResult{InstanceID: inst.ID, InstanceName: inst.Name}, nil
}

func verifyPlumeArchiveEntries(zr *zip.ReadCloser, manifest *PlumeArchiveManifest) error {
	expected := map[string]int64{plumeManifestName: 0}
	for _, f := range manifest.Files {
		expected["payload/"+f.Path] = f.Size
	}
	found := 0
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		size, ok := expected[zf.Name]
		if !ok {
			return ErrValidation
		}
		if size != 0 && int64(zf.UncompressedSize64) != size {
			return ErrValidation
		}
		found++
	}
	if found != len(expected) {
		return ErrValidation
	}
	return nil
}
