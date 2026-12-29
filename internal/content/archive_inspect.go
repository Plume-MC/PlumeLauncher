package content

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// PreviewImport inspects a folder or archive without writing anything and
// returns the metadata and validation status the UI shows before commit.
func (m *Manager) PreviewImport(ctx context.Context, sourcePath string) (ImportPreview, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return ImportPreview{}, err
	}
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return ImportPreview{}, ErrValidation
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return ImportPreview{}, ErrNotFound
		}
		return ImportPreview{}, err
	}
	if info.IsDir() {
		return m.previewPrismFolder(sourcePath)
	}
	zr, err := openSafeZip(sourcePath)
	if err != nil {
		return ImportPreview{}, err
	}
	defer zr.Close()
	if hasArchiveEntry(zr, plumeManifestName) {
		manifest, err := readPlumeManifest(zr)
		if err != nil {
			return ImportPreview{}, err
		}
		if err := verifyPlumeArchiveEntries(zr, manifest); err != nil {
			return ImportPreview{}, err
		}
		var total int64
		for _, f := range manifest.Files {
			total += f.Size
		}
		return ImportPreview{
			Format:        ExportFormatPlume,
			SourcePath:    sourcePath,
			Name:          manifest.Instance.Name,
			MCVersion:     manifest.Instance.GameVersion,
			Loader:        manifest.Instance.Loader,
			LoaderVersion: manifest.Instance.LoaderVersion,
			FileCount:     len(manifest.Files),
			TotalBytes:    total,
			IncludeWorlds: manifest.Options.IncludeWorlds,
		}, nil
	}
	if hasArchiveEntry(zr, "modrinth.index.json") {
		idx, err := readModpackIndexFromArchive(zr)
		if err != nil {
			return ImportPreview{}, err
		}
		loaderType, loaderVersion, loaderKey, supported := idx.Loader()
		if !supported {
			return ImportPreview{}, unsupportedLoaderError(loaderKey)
		}
		var total int64
		count := 0
		for _, f := range idx.Files {
			if !f.ClientIncluded() {
				continue
			}
			if len(f.Downloads) == 0 || m.validateDownloadURL(f.Downloads[0]) != nil {
				return ImportPreview{}, ErrValidation
			}
			count++
			total += f.FileSize
		}
		return ImportPreview{
			Format:        ExportFormatMRPack,
			SourcePath:    sourcePath,
			Name:          idx.Name,
			MCVersion:     idx.MinecraftVersion(),
			Loader:        string(loaderType),
			LoaderVersion: loaderVersion,
			FileCount:     count,
			TotalBytes:    total,
		}, nil
	}
	return previewPrismZip(sourcePath, zr)
}

func hasArchiveEntry(zr *zip.ReadCloser, name string) bool {
	for _, f := range zr.File {
		if f.Name == name {
			return true
		}
	}
	return false
}

func readSmallZipEntry(zr *zip.ReadCloser, name string) ([]byte, error) {
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		if f.UncompressedSize64 > maxManifestBytes {
			return nil, ErrValidation
		}
		rc, err := f.Open()
		if err != nil {
			return nil, ErrValidation
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, maxManifestBytes+1))
	}
	return nil, ErrValidation
}

func previewPrismZip(sourcePath string, zr *zip.ReadCloser) (ImportPreview, error) {
	var prefix string
	cfgFound, packFound := false, false
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dir := ""
		base := f.Name
		if i := strings.LastIndexByte(f.Name, '/'); i >= 0 {
			dir = f.Name[:i+1]
			base = f.Name[i+1:]
		}
		if base == "instance.cfg" || base == "mmc-pack.json" {
			if prefix != "" && prefix != dir {
				return ImportPreview{}, ErrValidation
			}
			prefix = dir
			if base == "instance.cfg" {
				cfgFound = true
			} else {
				packFound = true
			}
		}
	}
	if !cfgFound || !packFound {
		return ImportPreview{}, ErrValidation
	}
	cfgBytes, err := readSmallZipEntry(zr, prefix+"instance.cfg")
	if err != nil {
		return ImportPreview{}, err
	}
	packBytes, err := readSmallZipEntry(zr, prefix+"mmc-pack.json")
	if err != nil {
		return ImportPreview{}, err
	}
	cfg, err := parseInstanceCfg(strings.NewReader(string(cfgBytes)))
	if err != nil {
		return ImportPreview{}, err
	}
	pack, err := parseMMCPack(strings.NewReader(string(packBytes)))
	if err != nil {
		return ImportPreview{}, err
	}
	resolved, err := resolvePrismInstance(cfg, pack)
	if err != nil {
		return ImportPreview{}, err
	}
	gamePrefix := ""
	for _, candidate := range []string{".minecraft/", "minecraft/"} {
		if hasArchiveEntry(zr, prefix+candidate) || anyZipPrefix(zr, prefix+candidate) {
			gamePrefix = prefix + candidate
			break
		}
	}
	if gamePrefix == "" {
		return ImportPreview{}, ErrValidation
	}
	var total int64
	count := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !strings.HasPrefix(f.Name, gamePrefix) {
			continue
		}
		rel := strings.TrimPrefix(f.Name, gamePrefix)
		if !prismContentAllowed(rel) {
			continue
		}
		count++
		total += int64(f.UncompressedSize64)
	}
	return ImportPreview{
		Format:        ExportFormatPrism,
		SourcePath:    sourcePath,
		Name:          resolved.Name,
		MCVersion:     resolved.MCVersion,
		Loader:        string(resolved.Loader),
		LoaderVersion: resolved.LoaderVersion,
		FileCount:     count,
		TotalBytes:    total,
		IncludeWorlds: true,
	}, nil
}

func anyZipPrefix(zr *zip.ReadCloser, prefix string) bool {
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, prefix) {
			return true
		}
	}
	return false
}

func prismContentAllowed(rel string) bool {
	rel = strings.TrimPrefix(rel, "./")
	first, _, _ := strings.Cut(rel, "/")
	switch first {
	case "mods", "resourcepacks", "shaderpacks", "config", "saves":
		return true
	}
	_, ok := prismRootFiles[rel]
	return ok
}

func (m *Manager) previewPrismFolder(dir string) (ImportPreview, error) {
	root, err := findPrismRoot(dir)
	if err != nil {
		return ImportPreview{}, err
	}
	cfgFile, err := os.Open(filepath.Join(root, "instance.cfg"))
	if err != nil {
		return ImportPreview{}, ErrValidation
	}
	cfg, err := parseInstanceCfg(cfgFile)
	cfgFile.Close()
	if err != nil {
		return ImportPreview{}, err
	}
	packFile, err := os.Open(filepath.Join(root, "mmc-pack.json"))
	if err != nil {
		return ImportPreview{}, ErrValidation
	}
	pack, err := parseMMCPack(packFile)
	packFile.Close()
	if err != nil {
		return ImportPreview{}, err
	}
	resolved, err := resolvePrismInstance(cfg, pack)
	if err != nil {
		return ImportPreview{}, err
	}
	gameDir, err := prismMinecraftDir(root)
	if err != nil {
		return ImportPreview{}, err
	}
	var total int64
	count := 0
	for _, sub := range prismContentDirs {
		rootSub := filepath.Join(gameDir, sub)
		_ = filepath.WalkDir(rootSub, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 || !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			count++
			total += info.Size()
			return nil
		})
	}
	for name := range prismRootFiles {
		if info, err := os.Lstat(filepath.Join(gameDir, name)); err == nil && info.Mode().IsRegular() {
			count++
			total += info.Size()
		}
	}
	return ImportPreview{
		Format:        ExportFormatPrism,
		SourcePath:    dir,
		Name:          resolved.Name,
		MCVersion:     resolved.MCVersion,
		Loader:        string(resolved.Loader),
		LoaderVersion: resolved.LoaderVersion,
		FileCount:     count,
		TotalBytes:    total,
		IncludeWorlds: true,
	}, nil
}

// ImportInstance detects the source format, previews it, and commits the
// matching importer.
func (m *Manager) ImportInstance(ctx context.Context, sourcePath string, opts ImportOptions, progress DownloadProgressFunc) (ImportResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return ImportResult{}, err
	}
	preview, err := m.PreviewImport(ctx, sourcePath)
	if err != nil {
		return ImportResult{}, err
	}
	switch preview.Format {
	case ExportFormatPlume:
		return m.importPlumeArchive(ctx, sourcePath, opts.Name, opts.IncludeWorlds, progress)
	case ExportFormatMRPack:
		return m.ImportMRPack(ctx, sourcePath, opts.Name, progress)
	case ExportFormatPrism:
		return m.ImportPrism(ctx, sourcePath, opts.Name, opts.IncludeWorlds, progress)
	default:
		return ImportResult{}, ErrValidation
	}
}
