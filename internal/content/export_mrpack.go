package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"plumelauncher/internal/instances"
)

type mrpackOverride struct {
	Path string
	Size int64
}

func modpackLoaderKey(loader instances.LoaderType) (string, bool) {
	switch loader {
	case instances.LoaderFabric:
		return "fabric-loader", true
	case instances.LoaderQuilt:
		return "quilt-loader", true
	case instances.LoaderForge:
		return "forge", true
	case instances.LoaderNeoForge:
		return "neoforge", true
	case instances.LoaderLegacyFabric:
		return "fabric-loader", true
	case "", instances.LoaderVanilla:
		return "", true
	}
	return "", false
}

// mrpackDownloadEntry turns a tracked local file back into a files[] entry
// only when its current bytes and filename still match the Modrinth version.
func (m *Manager) mrpackDownloadEntry(ctx context.Context, entry PlumeArchiveFile, full string, rec InstalledRecord, ok bool) *ModpackFile {
	if !ok || (entry.Role != "mod" && entry.Role != "resourcepack" && entry.Role != "shaderpack") {
		return nil
	}
	version, err := m.modrinth().GetVersion(ctx, rec.VersionID)
	if err != nil {
		return nil
	}
	sha1sum, err := fileSHA1(full)
	if err != nil {
		return nil
	}
	for i := range version.Files {
		vf := &version.Files[i]
		if vf.SHA1() != sha1sum || vf.URL == "" || vf.Filename != filepath.Base(entry.Path) {
			continue
		}
		if err := m.validateDownloadURL(vf.URL); err != nil {
			return nil
		}
		return &ModpackFile{
			Path:      entry.Path,
			Hashes:    map[string]string{"sha1": vf.SHA1(), "sha512": vf.SHA512()},
			Downloads: []string{vf.URL},
			FileSize:  vf.Size,
		}
	}
	return nil
}

func (m *Manager) exportMRPack(ctx context.Context, instanceID string, opts ExportOptions, progress DownloadProgressFunc) (ExportResult, error) {
	if strings.TrimSpace(opts.DestinationPath) == "" {
		return ExportResult{}, ErrValidation
	}
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return ExportResult{}, ErrNotFound
	}
	loaderKey, ok := modpackLoaderKey(inst.Loader)
	if !ok {
		return ExportResult{}, ErrValidation
	}
	if loaderKey != "" && strings.TrimSpace(inst.LoaderVersion) == "" {
		return ExportResult{}, ErrValidation
	}
	collected, gameDir, err := m.collectPlumeFiles(instanceID, false)
	if err != nil {
		return ExportResult{}, err
	}
	records, err := m.InstalledRecords(instanceID)
	if err != nil {
		return ExportResult{}, err
	}
	byKindFile := map[string]InstalledRecord{}
	for _, r := range records {
		if r.VersionID != "" && r.World == "" {
			byKindFile[r.Kind+"\x00"+r.FileName] = r
		}
	}

	manifest := ModpackIndex{
		FormatVersion: 1,
		Game:          "minecraft",
		VersionID:     "plume-export",
		Name:          inst.Name,
		Summary:       "Exported by Plume Launcher",
		Dependencies:  map[string]string{"minecraft": inst.MCVersion},
	}
	if loaderKey != "" {
		manifest.Dependencies[loaderKey] = inst.LoaderVersion
	}
	var overrides []mrpackOverride
	var totalBytes int64
	for _, entry := range collected {
		full, err := resolveUnderGameDir(gameDir, entry.Path)
		if err != nil {
			return ExportResult{}, err
		}
		rec, tracked := byKindFile[entry.Role+"\x00"+filepath.Base(entry.Path)]
		if dl := m.mrpackDownloadEntry(ctx, entry, full, rec, tracked); dl != nil {
			manifest.Files = append(manifest.Files, *dl)
			totalBytes += dl.FileSize
			continue
		}
		overrides = append(overrides, mrpackOverride{Path: entry.Path, Size: entry.Size})
		totalBytes += entry.Size
	}

	var done int64
	err = writeZipAtomic(ctx, opts.DestinationPath, func(ctx context.Context, zw *zip.Writer) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "modrinth.index.json", Method: zip.Deflate})
		if err != nil {
			return err
		}
		if err := json.NewEncoder(w).Encode(manifest); err != nil {
			return err
		}
		for _, f := range manifest.Files {
			done += f.FileSize
			if progress != nil {
				progress(done, totalBytes)
			}
		}
		for _, ov := range overrides {
			if err := ctx.Err(); err != nil {
				return err
			}
			src, err := resolveUnderGameDir(gameDir, ov.Path)
			if err != nil {
				return err
			}
			in, err := os.Open(src)
			if err != nil {
				return err
			}
			w, err := zw.CreateHeader(&zip.FileHeader{Name: "overrides/" + ov.Path, Method: zip.Deflate})
			if err != nil {
				in.Close()
				return err
			}
			n, copyErr := copyWithContext(ctx, w, in)
			in.Close()
			if copyErr != nil {
				return copyErr
			}
			done += n
			if progress != nil {
				progress(done, totalBytes)
			}
		}
		return nil
	})
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: opts.DestinationPath, FileCount: len(manifest.Files) + len(overrides), TotalBytes: totalBytes}, nil
}
