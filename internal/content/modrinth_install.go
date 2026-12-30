package content

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"plumelauncher/internal/security"
)

// InstallRequest describes one Modrinth version installation. World is
// required for datapacks and ignored otherwise; TargetName optionally
// names the folder for world installs.
type InstallRequest struct {
	Kind       string
	VersionID  string
	World      string
	TargetName string
}

func (m *Manager) validateDownloadURL(raw string) error {
	if m.ValidateURL != nil {
		return m.ValidateURL(raw)
	}
	return security.ValidateArtifactURL(raw)
}

func sanitizeWorldTarget(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}

// InstallModrinthVersion downloads one Modrinth version file into the
// instance folder for its kind, records it in the installed sidecar,
// and replaces a previously installed file of the same project.
func (m *Manager) InstallModrinthVersion(ctx context.Context, instanceID string, req InstallRequest, progress DownloadProgressFunc) (InstalledRecord, error) {
	projectType, ok := projectTypeForKind(req.Kind)
	if !ok || projectType == "modpack" {
		return InstalledRecord{}, ErrValidation
	}
	gameDir, err := m.GameDir(instanceID)
	if err != nil {
		return InstalledRecord{}, err
	}

	version, err := m.modrinth().GetVersion(ctx, req.VersionID)
	if err != nil {
		return InstalledRecord{}, err
	}
	file := version.PrimaryFile()
	if file == nil {
		return InstalledRecord{}, ErrValidation
	}
	if err := m.validateDownloadURL(file.URL); err != nil {
		return InstalledRecord{}, fmt.Errorf("%w: untrusted file URL", ErrValidation)
	}
	if err := validateEntryName(file.Filename); err != nil {
		return InstalledRecord{}, ErrValidation
	}

	previous, hadPrevious := m.FindInstalledByProject(instanceID, version.ProjectID)
	if req.Kind == string(KindDatapack) {
		previous, hadPrevious = m.FindInstalledByProjectInWorld(instanceID, version.ProjectID, req.World)
	}

	// World projects install as a folder via the validated importer.
	if projectType == "world" {
		return m.installWorldVersion(ctx, instanceID, gameDir, version, file, req, previous, hadPrevious, progress)
	}

	destRel, err := installDestRel(req.Kind, req.World, file.Filename)
	if err != nil {
		return InstalledRecord{}, err
	}
	destPath, err := resolveUnderGameDir(gameDir, destRel)
	if err != nil {
		return InstalledRecord{}, err
	}
	if _, err := os.Lstat(destPath); err == nil && !(hadPrevious && previous.FileName == file.Filename) {
		return InstalledRecord{}, ErrConflict
	}

	gotSHA1, err := m.modrinth().DownloadToFile(ctx, file.URL, destPath, file.SHA512(), file.SHA1(), file.Size, progress)
	if err != nil {
		return InstalledRecord{}, err
	}

	if hadPrevious && previous.FileName != file.Filename {
		oldRel, err := installDestRel(req.Kind, req.World, previous.FileName)
		if err == nil {
			if oldPath, err := resolveUnderGameDir(gameDir, oldRel); err == nil {
				os.Remove(oldPath)
			}
		}
	}

	record := InstalledRecord{
		FileName:      file.Filename,
		Kind:          req.Kind,
		World:         req.World,
		ProjectID:     version.ProjectID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
		SHA1:          gotSHA1,
		Source:        "modrinth",
	}
	if req.Kind != string(KindDatapack) {
		record.World = ""
	}
	if err := m.recordInstalled(gameDir, record); err != nil {
		return InstalledRecord{}, err
	}
	return record, nil
}

func installDestRel(kind, world, fileName string) (string, error) {
	if err := validateEntryName(fileName); err != nil {
		return "", err
	}
	switch kind {
	case string(KindMod), string(KindResourcePack), string(KindShaderPack):
		dirName, _ := Kind(kind).dirName()
		return dirName + "/" + fileName, nil
	case string(KindDatapack):
		if err := validateEntryName(world); err != nil {
			return "", err
		}
		return "saves/" + world + "/datapacks/" + fileName, nil
	}
	return "", ErrValidation
}

func (m *Manager) installWorldVersion(ctx context.Context, instanceID, gameDir string, version *Version, file *VersionFile, req InstallRequest, previous InstalledRecord, hadPrevious bool, progress DownloadProgressFunc) (InstalledRecord, error) {
	target := sanitizeWorldTarget(req.TargetName)
	if target == "" {
		target = sanitizeWorldTarget(strings.TrimSuffix(file.Filename, filepath.Ext(file.Filename)))
	}
	if err := validateEntryName(target); err != nil {
		return InstalledRecord{}, ErrValidation
	}

	cacheDir, err := security.ResolveUnderRoot(m.DataRoot, "cache/modrinth-downloads")
	if err != nil {
		return InstalledRecord{}, ErrValidation
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return InstalledRecord{}, err
	}
	tempPath := filepath.Join(cacheDir, version.ID+".zip")
	defer os.Remove(tempPath)

	gotSHA1, err := m.modrinth().DownloadToFile(ctx, file.URL, tempPath, file.SHA512(), file.SHA1(), file.Size, progress)
	if err != nil {
		return InstalledRecord{}, err
	}
	imported, err := m.ImportWorld(ctx, instanceID, tempPath, target)
	if err != nil {
		return InstalledRecord{}, err
	}
	_ = imported

	record := InstalledRecord{
		FileName:      target,
		Kind:          req.Kind,
		ProjectID:     version.ProjectID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
		SHA1:          gotSHA1,
		Source:        "modrinth",
	}
	if err := m.recordInstalled(gameDir, record); err != nil {
		return InstalledRecord{}, err
	}
	return record, nil
}
