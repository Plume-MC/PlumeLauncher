package content

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/security"
)

var (
	ErrNotFound          = errors.New("content not found")
	ErrConflict          = errors.New("content conflict")
	ErrValidation        = errors.New("invalid content request")
	ErrUnsupportedLoader = errors.New("unsupported loader")
)

// Kind identifies a local content category inside an instance.
type Kind string

const (
	KindMod          Kind = "mod"
	KindResourcePack Kind = "resourcepack"
	KindShaderPack   Kind = "shaderpack"
	KindDatapack     Kind = "datapack"
	KindWorld        Kind = "world"
	KindServer       Kind = "server"
	KindScreenshot   Kind = "screenshot"
)

// dirName is the .minecraft-relative folder for simple file-based kinds.
// Datapacks, worlds, servers, and screenshots have custom locations.
func (k Kind) dirName() (string, bool) {
	switch k {
	case KindMod:
		return "mods", true
	case KindResourcePack:
		return "resourcepacks", true
	case KindShaderPack:
		return "shaderpacks", true
	}
	return "", false
}

// Entry is one local content item. Name is the display name with any
// ".disabled" suffix removed; FileName is the actual on-disk name.
type Entry struct {
	Kind       Kind      `json:"kind"`
	Name       string    `json:"name"`
	FileName   string    `json:"fileName"`
	World      string    `json:"world,omitempty"`
	Enabled    bool      `json:"enabled"`
	IsDir      bool      `json:"isDir"`
	Size       int64     `json:"size"`
	ModTime    time.Time `json:"modTime"`
	ModID      string    `json:"modId,omitempty"`
	ModName    string    `json:"modName,omitempty"`
	Version    string    `json:"version,omitempty"`
	PackFormat int       `json:"packFormat,omitempty"`
	Valid      bool      `json:"valid"`
	Issue      string    `json:"issue,omitempty"`
	// ProjectID/VersionID/Source are filled from the installed sidecar
	// (or hash detection) when the file came from Modrinth.
	ProjectID string `json:"projectId,omitempty"`
	VersionID string `json:"versionId,omitempty"`
	Source    string `json:"source,omitempty"`
}

// World is one saved world under saves/.
type World struct {
	Name        string    `json:"name"`
	SizeBytes   int64     `json:"sizeBytes"`
	ModTime     time.Time `json:"modTime"`
	HasLevelDat bool      `json:"hasLevelDat"`
}

// ServerEntry is one multiplayer server listed in servers.dat.
type ServerEntry struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	AcceptTextures bool   `json:"acceptTextures"`
	HasIcon        bool   `json:"hasIcon"`
}

// Screenshot is one image file in the screenshots folder.
type Screenshot struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
}

// Manager resolves and operates on an instance's local content. It owns
// no state beyond the data root and the instance registry lookup.
type Manager struct {
	DataRoot  string
	Instances *instances.Manager
	// ModrinthClient is the Modrinth API client; nil means the default
	// public-API client is created lazily.
	ModrinthClient *ModrinthClient
	// ValidateURL overrides download URL validation in tests; nil means
	// security.ValidateArtifactURL.
	ValidateURL func(string) error
}

func (m *Manager) modrinth() *ModrinthClient {
	if m.ModrinthClient == nil {
		m.ModrinthClient = NewModrinthClient()
	}
	return m.ModrinthClient
}

// NewManager creates a content manager for a data root.
func NewManager(dataRoot string, inst *instances.Manager) *Manager {
	return &Manager{DataRoot: dataRoot, Instances: inst}
}

// Modrinth returns the manager's Modrinth API client.
func (m *Manager) Modrinth() *ModrinthClient {
	return m.modrinth()
}

const disabledSuffix = ".disabled"

func validateEntryName(name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return ErrValidation
	}
	if filepath.Base(name) != name {
		return ErrValidation
	}
	return nil
}

func displayName(fileName string) string {
	return strings.TrimSuffix(fileName, disabledSuffix)
}

// GameDir returns the instance's .minecraft directory, verified to stay
// under the data root.
func (m *Manager) GameDir(instanceID string) (string, error) {
	if m == nil || m.Instances == nil || m.DataRoot == "" || instanceID == "" {
		return "", ErrValidation
	}
	instDir, err := m.Instances.Dir(instanceID)
	if err != nil {
		return "", ErrNotFound
	}
	rel, err := filepath.Rel(m.DataRoot, instDir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", ErrValidation
	}
	resolved, err := security.ResolveUnderRoot(m.DataRoot, filepath.ToSlash(filepath.Join(rel, ".minecraft")))
	if err != nil {
		return "", ErrValidation
	}
	return resolved, nil
}

// resolveUnderGameDir resolves a slash-relative path under the game dir.
func resolveUnderGameDir(gameDir, relSlash string) (string, error) {
	resolved, err := security.ResolveUnderRoot(gameDir, relSlash)
	if err != nil {
		return "", ErrValidation
	}
	return resolved, nil
}
