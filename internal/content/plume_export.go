package content

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"plumelauncher/internal/instances"
)

var plumeConfigRootFiles = map[string]struct{}{
	"options.txt":        {},
	"optionsof.txt":      {},
	"optionsshaders.txt": {},
	"iris.properties":    {},
}

// collectPlumeFiles walks only the portable content allowlist; logs,
// screenshots, symlinks, and unknown folders are skipped.
func (m *Manager) collectPlumeFiles(instanceID string, includeWorlds bool) ([]PlumeArchiveFile, string, error) {
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return nil, "", err
	}
	var out []PlumeArchiveFile
	addTree := func(relDir, role string, datapacks bool) error {
		root, err := resolveUnderGameDir(gameDir, relDir)
		if err != nil {
			return err
		}
		if _, err := os.Stat(root); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		return filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 || !d.Type().IsRegular() {
				return nil
			}
			rel, err := filepath.Rel(gameDir, path)
			if err != nil {
				return err
			}
			slash := filepath.ToSlash(rel)
			if err := validateArchivePath(slash); err != nil {
				return err
			}
			r := role
			if datapacks && strings.Contains(slash, "/datapacks/") {
				r = "datapack"
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			sum, err := hashFileSHA256(path)
			if err != nil {
				return err
			}
			out = append(out, PlumeArchiveFile{Path: slash, SHA256: sum, Size: info.Size(), Role: r})
			return nil
		})
	}
	for _, item := range []struct {
		dir       string
		role      string
		datapacks bool
	}{
		{"mods", "mod", false},
		{"resourcepacks", "resourcepack", false},
		{"shaderpacks", "shaderpack", false},
		{"config", "config", false},
	} {
		if err := addTree(item.dir, item.role, item.datapacks); err != nil {
			return nil, "", err
		}
	}
	for name := range plumeConfigRootFiles {
		full, err := resolveUnderGameDir(gameDir, name)
		if err != nil {
			return nil, "", err
		}
		info, err := os.Lstat(full)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		sum, err := hashFileSHA256(full)
		if err != nil {
			return nil, "", err
		}
		out = append(out, PlumeArchiveFile{Path: name, SHA256: sum, Size: info.Size(), Role: "config"})
	}
	if includeWorlds {
		if err := addTree("saves", "world", true); err != nil {
			return nil, "", err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, gameDir, nil
}

func (m *Manager) exportPlumeArchive(ctx context.Context, instanceID string, opts ExportOptions, progress DownloadProgressFunc) (ExportResult, error) {
	if strings.TrimSpace(opts.DestinationPath) == "" {
		return ExportResult{}, ErrValidation
	}
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return ExportResult{}, ErrNotFound
	}
	files, gameDir, err := m.collectPlumeFiles(instanceID, opts.IncludeWorlds)
	if err != nil {
		return ExportResult{}, err
	}
	manifest := PlumeArchiveManifest{
		SchemaVersion:    plumeArchiveSchemaVersion,
		Kind:             plumeArchiveKind,
		CreatedByVersion: "1.4.0",
		Instance: PlumeInstanceInfo{
			Name:          inst.Name,
			GameVersion:   inst.MCVersion,
			Loader:        string(inst.Loader),
			LoaderVersion: inst.LoaderVersion,
		},
		Settings: plumeSettingsFromInstance(inst.Settings),
		Files:    files,
		Options:  PlumeArchiveOptions{IncludeWorlds: opts.IncludeWorlds},
	}
	if err := validatePlumeManifest(&manifest); err != nil {
		return ExportResult{}, err
	}
	var totalBytes int64
	for _, f := range files {
		totalBytes += f.Size
	}
	var done int64
	err = writeZipAtomic(ctx, opts.DestinationPath, func(ctx context.Context, zw *zip.Writer) error {
		header, err := zw.CreateHeader(&zip.FileHeader{Name: plumeManifestName, Method: zip.Deflate})
		if err != nil {
			return err
		}
		if err := json.NewEncoder(header).Encode(manifest); err != nil {
			return err
		}
		for _, entry := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			src, err := resolveUnderGameDir(gameDir, entry.Path)
			if err != nil {
				return err
			}
			in, err := os.Open(src)
			if err != nil {
				return err
			}
			w, err := zw.CreateHeader(&zip.FileHeader{Name: "payload/" + entry.Path, Method: zip.Deflate})
			if err != nil {
				in.Close()
				return err
			}
			h := sha256.New()
			n, copyErr := copyWithContext(ctx, io.MultiWriter(w, h), in)
			in.Close()
			if copyErr != nil {
				return copyErr
			}
			if n != entry.Size || hex.EncodeToString(h.Sum(nil)) != entry.SHA256 {
				return ErrValidation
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
	return ExportResult{Path: opts.DestinationPath, FileCount: len(files), TotalBytes: totalBytes}, nil
}

func plumeSettingsFromInstance(s instances.Settings) PlumeArchiveSettings {
	out := PlumeArchiveSettings{
		MinRamMB:      s.MinRamMB,
		MaxRamMB:      s.MaxRamMB,
		ResolutionW:   s.ResolutionW,
		ResolutionH:   s.ResolutionH,
		JVMArgs:       s.JVMArgs,
		WindowMode:    s.WindowMode,
		GPUPreference: s.GPUPreference,
	}
	return out
}
