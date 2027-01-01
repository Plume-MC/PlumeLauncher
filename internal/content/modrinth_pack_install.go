package content

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ModpackInstallResult identifies the instance a modpack created.
type ModpackInstallResult struct {
	InstanceID   string
	InstanceName string
}

func unsupportedLoaderError(loader string) error {
	return fmt.Errorf("%w: %w: %s", ErrValidation, ErrUnsupportedLoader, loader)
}

func modpackKindForPath(p string) (kind, world string) {
	parts := strings.Split(p, "/")
	if len(parts) == 0 {
		return "", ""
	}
	switch parts[0] {
	case "mods":
		return string(KindMod), ""
	case "resourcepacks":
		return string(KindResourcePack), ""
	case "shaderpacks":
		return string(KindShaderPack), ""
	case "saves":
		if len(parts) >= 4 && parts[2] == "datapacks" {
			return string(KindDatapack), parts[1]
		}
		return string(KindWorld), ""
	}
	return "", ""
}

// InstallModpack installs a Modrinth modpack version as a new instance:
// create the instance, download its client files, then apply overrides.
// nameOverride, when non-empty, names the new instance instead of the
// pack's own name. On any failure the half-created instance is removed.
func (m *Manager) InstallModpack(ctx context.Context, versionID, nameOverride string, progress DownloadProgressFunc) (ModpackInstallResult, error) {
	version, err := m.modrinth().GetVersion(ctx, versionID)
	if err != nil {
		return ModpackInstallResult{}, err
	}
	file := version.PrimaryFile()
	if file == nil || !strings.HasSuffix(strings.ToLower(file.Filename), ".mrpack") {
		return ModpackInstallResult{}, ErrValidation
	}
	if err := m.validateDownloadURL(file.URL); err != nil {
		return ModpackInstallResult{}, fmt.Errorf("%w: untrusted file URL", ErrValidation)
	}

	cacheDir, err := resolveUnderGameDir(m.DataRoot, "cache/modrinth-downloads")
	if err != nil {
		return ModpackInstallResult{}, ErrValidation
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return ModpackInstallResult{}, err
	}
	packPath := filepath.Join(cacheDir, version.ID+".mrpack")
	defer os.Remove(packPath)

	// First pass needs the index, so download the pack before totals are
	// exact; progress during the pack download reports the pack share.
	if _, err := m.modrinth().DownloadToFile(ctx, file.URL, packPath, file.SHA512(), file.SHA1(), file.Size, progress); err != nil {
		return ModpackInstallResult{}, err
	}
	idx, err := ReadModpackIndex(packPath)
	if err != nil {
		return ModpackInstallResult{}, err
	}

	packName := strings.TrimSpace(nameOverride)
	if packName == "" {
		packName = idx.Name
	}
	if packName == "" {
		if project, err := m.modrinth().GetProject(ctx, version.ProjectID); err == nil && project.Title != "" {
			packName = project.Title
		} else {
			packName = "Modpack"
		}
	}
	return m.installModpackIndex(ctx, packPath, idx, packName, version, progress, file.Size)
}

// installModpackIndex is shared by Modrinth downloads and local .mrpack
// imports. baseDone is the pack file size already reported by the caller.
func (m *Manager) installModpackIndex(ctx context.Context, packPath string, idx *ModpackIndex, packName string, version *Version, progress DownloadProgressFunc, baseDone int64) (ModpackInstallResult, error) {
	loaderType, loaderVersion, loaderKey, supported := idx.Loader()
	if !supported {
		return ModpackInstallResult{}, unsupportedLoaderError(loaderKey)
	}
	var included []ModpackFile
	grandTotal := baseDone
	for _, f := range idx.Files {
		if !f.ClientIncluded() {
			continue
		}
		if len(f.Downloads) == 0 || f.Downloads[0] == "" {
			return ModpackInstallResult{}, ErrValidation
		}
		if err := m.validateDownloadURL(f.Downloads[0]); err != nil {
			return ModpackInstallResult{}, fmt.Errorf("%w: untrusted file URL", ErrValidation)
		}
		if err := validatePackPath(f.Path); err != nil {
			return ModpackInstallResult{}, err
		}
		included = append(included, f)
		grandTotal += f.FileSize
	}
	if strings.TrimSpace(packName) == "" {
		packName = "Modpack"
	}

	inst, err := m.Instances.CreateWithLoaderVersion(packName, idx.MinecraftVersion(), loaderType, loaderVersion)
	if err != nil {
		return ModpackInstallResult{}, err
	}
	success := false
	defer func() {
		if !success {
			_ = m.Instances.Delete(inst.ID)
		}
	}()

	gameDir, err := m.GameDir(inst.ID)
	if err != nil {
		return ModpackInstallResult{}, err
	}
	doneBase := baseDone
	for _, f := range included {
		if err := ctx.Err(); err != nil {
			return ModpackInstallResult{}, err
		}
		destPath, err := resolveUnderGameDir(gameDir, f.Path)
		if err != nil {
			return ModpackInstallResult{}, err
		}
		aggProgress := func(done, total int64) {
			if progress != nil {
				progress(doneBase+done, grandTotal)
			}
		}
		gotSHA1, err := m.modrinth().DownloadToFile(ctx, f.Downloads[0], destPath, f.SHA512(), f.SHA1(), f.FileSize, aggProgress)
		if err != nil {
			return ModpackInstallResult{}, err
		}
		doneBase += f.FileSize
		if version != nil {
			kind, world := modpackKindForPath(f.Path)
			_ = m.recordInstalled(gameDir, InstalledRecord{
				FileName:      filepath.ToSlash(f.Path),
				Kind:          kind,
				World:         world,
				ProjectID:     version.ProjectID,
				VersionID:     version.ID,
				VersionNumber: version.VersionNumber,
				SHA1:          gotSHA1,
				Source:        "modrinth-modpack",
			})
		}
	}

	if err := applyModpackOverrides(ctx, packPath, gameDir); err != nil {
		return ModpackInstallResult{}, err
	}

	m.applyModpackIcon(ctx, packPath, inst.ID, version)

	success = true
	return ModpackInstallResult{InstanceID: inst.ID, InstanceName: inst.Name}, nil
}

func applyModpackOverrides(ctx context.Context, packPath, gameDir string) error {
	zr, err := zip.OpenReader(packPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, prefix := range []string{"overrides/", "client-overrides/"} {
		for _, f := range zr.File {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !strings.HasPrefix(f.Name, prefix) || f.FileInfo().IsDir() {
				continue
			}
			rel := strings.TrimPrefix(f.Name, prefix)
			if rel == "" {
				continue
			}
			if err := validatePackPath(rel); err != nil {
				return err
			}
			target, err := resolveUnderGameDir(gameDir, rel)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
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
	}
	return nil
}
