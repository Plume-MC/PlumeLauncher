package content

import (
	"archive/zip"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"

	"plumelauncher/internal/instances"
)

const (
	plumeArchiveKind          = "plume-instance"
	plumeArchiveSchemaVersion = 1
	plumeManifestName         = "manifest.json"
	maxManifestBytes          = 4 << 20
)

// PlumeArchiveManifest is the manifest.json of a Plume archive zip.
type PlumeArchiveManifest struct {
	SchemaVersion    int                  `json:"schemaVersion"`
	Kind             string               `json:"kind"`
	CreatedByVersion string               `json:"createdByVersion,omitempty"`
	Instance         PlumeInstanceInfo    `json:"instance"`
	Settings         PlumeArchiveSettings `json:"settings,omitempty"`
	Files            []PlumeArchiveFile   `json:"files"`
	Options          PlumeArchiveOptions  `json:"options,omitempty"`
}

type PlumeInstanceInfo struct {
	Name          string `json:"name"`
	GameVersion   string `json:"gameVersion"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion,omitempty"`
}

// PlumeArchiveSettings is an allowlist of portable settings; paths to Java,
// wrapper commands, and tokens are intentionally absent.
type PlumeArchiveSettings struct {
	MinRamMB      *int    `json:"minRamMb,omitempty"`
	MaxRamMB      *int    `json:"maxRamMb,omitempty"`
	ResolutionW   *int    `json:"resolutionW,omitempty"`
	ResolutionH   *int    `json:"resolutionH,omitempty"`
	JVMArgs       *string `json:"jvmArgs,omitempty"`
	WindowMode    *string `json:"windowMode,omitempty"`
	GPUPreference *string `json:"gpuPreference,omitempty"`
}

type PlumeArchiveFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Role   string `json:"role"`
}

type PlumeArchiveOptions struct {
	IncludeWorlds bool `json:"includeWorlds"`
}

var plumeAllowedRoles = map[string]struct{}{
	"mod":          {},
	"resourcepack": {},
	"shaderpack":   {},
	"datapack":     {},
	"world":        {},
	"config":       {},
}

// ParsePlumeManifest decodes and validates a Plume archive manifest.
func ParsePlumeManifest(r io.Reader) (*PlumeArchiveManifest, error) {
	limited := io.LimitReader(r, maxManifestBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, ErrValidation
	}
	if len(data) > maxManifestBytes {
		return nil, ErrValidation
	}
	var m PlumeArchiveManifest
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, ErrValidation
	}
	if err := validatePlumeManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

func validatePlumeManifest(m *PlumeArchiveManifest) error {
	if m.SchemaVersion != plumeArchiveSchemaVersion || m.Kind != plumeArchiveKind {
		return fmt.Errorf("%w: unsupported archive schema or kind", ErrValidation)
	}
	name := strings.TrimSpace(m.Instance.Name)
	if name == "" || strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
		return ErrValidation
	}
	if strings.TrimSpace(m.Instance.GameVersion) == "" || strings.ContainsAny(m.Instance.GameVersion, "/\\") {
		return ErrValidation
	}
	switch instances.LoaderType(m.Instance.Loader) {
	case instances.LoaderVanilla:
		m.Instance.LoaderVersion = ""
	case instances.LoaderFabric, instances.LoaderQuilt, instances.LoaderForge, instances.LoaderNeoForge, instances.LoaderLegacyFabric:
		if strings.ContainsAny(m.Instance.LoaderVersion, "/\\") || strings.ContainsRune(m.Instance.LoaderVersion, 0) {
			return ErrValidation
		}
		if (m.Instance.Loader == string(instances.LoaderForge) || m.Instance.Loader == string(instances.LoaderNeoForge)) && strings.TrimSpace(m.Instance.LoaderVersion) == "" {
			return ErrValidation
		}
	default:
		return fmt.Errorf("%w: %w: %s", ErrValidation, ErrUnsupportedLoader, m.Instance.Loader)
	}
	if err := validateArchiveSettings(m.Settings); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(m.Files))
	for i := range m.Files {
		f := &m.Files[i]
		if err := validateArchivePath(f.Path); err != nil {
			return err
		}
		if _, dup := seen[f.Path]; dup {
			return ErrValidation
		}
		seen[f.Path] = struct{}{}
		role := f.Role
		if _, ok := plumeAllowedRoles[role]; !ok {
			return ErrValidation
		}
		if !roleMatchesPath(role, f.Path) {
			return ErrValidation
		}
		if f.Size < 0 || len(f.SHA256) != 64 {
			return ErrValidation
		}
		if _, err := hex.DecodeString(f.SHA256); err != nil {
			return ErrValidation
		}
	}
	return nil
}

func validateArchiveSettings(s PlumeArchiveSettings) error {
	for _, v := range []*int{s.MinRamMB, s.MaxRamMB, s.ResolutionW, s.ResolutionH} {
		if v != nil && *v < 0 {
			return ErrValidation
		}
	}
	if s.WindowMode != nil {
		switch *s.WindowMode {
		case "", "windowed", "borderless", "fullscreen":
		default:
			return ErrValidation
		}
	}
	if s.GPUPreference != nil {
		switch *s.GPUPreference {
		case "", "auto", "high-performance", "power-saving":
		default:
			return ErrValidation
		}
	}
	return nil
}

func roleMatchesPath(role, p string) bool {
	switch role {
	case "mod":
		return strings.HasPrefix(p, "mods/")
	case "resourcepack":
		return strings.HasPrefix(p, "resourcepacks/")
	case "shaderpack":
		return strings.HasPrefix(p, "shaderpacks/")
	case "datapack":
		return strings.HasPrefix(p, "saves/") && strings.Contains(p, "/datapacks/")
	case "world":
		return strings.HasPrefix(p, "saves/")
	case "config":
		return strings.HasPrefix(p, "config/") || path.Dir(p) == "."
	}
	return false
}

// ReadPlumeManifest reads and validates manifest.json from a Plume archive.
func ReadPlumeManifest(zipPath string) (*PlumeArchiveManifest, error) {
	zr, err := openSafeZip(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return readPlumeManifest(zr)
}

func readPlumeManifest(zr *zip.ReadCloser) (*PlumeArchiveManifest, error) {
	for _, f := range zr.File {
		if f.Name != plumeManifestName {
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
		return ParsePlumeManifest(rc)
	}
	return nil, fmt.Errorf("%w: missing %s", ErrValidation, plumeManifestName)
}
