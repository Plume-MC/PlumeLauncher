package content

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"io"
	"strings"

	_ "golang.org/x/image/webp"
)

// modpackIconMaxBytes caps pack/project icon payloads.
const modpackIconMaxBytes = 8 << 20

// iconImageCandidates lists image entry paths tried in order when a pack
// itself carries an icon.
func iconImageCandidates() []string {
	return []string{"icon.png", "icon.jpg", "icon.jpeg", "icon.webp", "pack.png", "pack.jpg"}
}

func packIconFromZip(zr *zip.ReadCloser) []byte {
	want := map[string]struct{}{}
	for _, name := range iconImageCandidates() {
		want[name] = struct{}{}
	}
	var fallback []byte
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean := strings.TrimPrefix(f.Name, "/")
		lower := strings.ToLower(clean)
		if _, ok := want[lower]; !ok {
			continue
		}
		if f.UncompressedSize64 > modpackIconMaxBytes {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, modpackIconMaxBytes+1))
		rc.Close()
		if err != nil || int64(len(data)) > modpackIconMaxBytes {
			continue
		}
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			continue
		}
		if fallback == nil {
			fallback = data
		}
		for _, cand := range iconImageCandidates() {
			if cand == lower {
				return data
			}
		}
	}
	return fallback
}

// ModpackIconBytes reopens a pack archive and returns its embedded icon.
func (m *Manager) ModpackIconBytes(packPath string) []byte {
	zr, err := zip.OpenReader(packPath)
	if err != nil {
		return nil
	}
	defer zr.Close()
	return packIconFromZip(zr)
}

// applyModpackIcon stores the best available icon for a fresh instance:
// the project icon from Modrinth when the version names a project, else
// an icon embedded in the pack archive. Failures leave the loader icon.
func (m *Manager) applyModpackIcon(ctx context.Context, packPath, instanceID string, version *Version) {
	if ctx.Err() != nil {
		return
	}
	var data []byte
	source := ""
	if version != nil && version.ProjectID != "" {
		if project, err := m.modrinth().GetProject(ctx, version.ProjectID); err == nil && project.IconURL != "" {
			if err := m.validateDownloadURL(project.IconURL); err == nil {
				if icon, err := m.modrinth().DownloadBytes(ctx, project.IconURL, 512<<10); err == nil {
					data = icon
					source = ModrinthIconSource(version.ProjectID)
				}
			}
		}
	}
	if len(data) == 0 {
		data = m.ModpackIconBytes(packPath)
	}
	if len(data) == 0 || ctx.Err() != nil {
		return
	}
	if err := m.Instances.SetIcon(instanceID, data); err != nil {
		return
	}
	if source != "" {
		_ = m.Instances.SetIconSource(instanceID, source)
	}
}

// RefreshModrinthIcon re-downloads the project icon named by an
// instance's icon source. Manual icons have no source and are kept.
func (m *Manager) RefreshModrinthIcon(ctx context.Context, instanceID string) error {
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return err
	}
	if inst == nil || !strings.HasPrefix(inst.IconSource, "modrinth:") {
		return nil
	}
	projectID := strings.TrimPrefix(inst.IconSource, "modrinth:")
	project, err := m.modrinth().GetProject(ctx, projectID)
	if err != nil {
		return err
	}
	if project.IconURL == "" {
		return nil
	}
	if err := m.validateDownloadURL(project.IconURL); err != nil {
		return err
	}
	data, err := m.modrinth().DownloadBytes(ctx, project.IconURL, 512<<10)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return m.Instances.SetIcon(instanceID, data)
}
