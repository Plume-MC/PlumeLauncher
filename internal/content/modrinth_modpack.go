package content

import (
	"archive/zip"
	"encoding/json"
	"io"
	"path"
	"strings"

	"plumelauncher/internal/instances"
)

// ModpackIndex is the modrinth.index.json manifest of a .mrpack file.
type ModpackIndex struct {
	FormatVersion int               `json:"formatVersion"`
	Game          string            `json:"game"`
	VersionID     string            `json:"versionId"`
	Name          string            `json:"name"`
	Summary       string            `json:"summary"`
	Dependencies  map[string]string `json:"dependencies"`
	Files         []ModpackFile     `json:"files"`
}

// ModpackFile is one downloadable file entry of a modpack.
type ModpackFile struct {
	Path      string            `json:"path"`
	Hashes    map[string]string `json:"hashes"`
	Env       *ModpackEnv       `json:"env,omitempty"`
	Downloads []string          `json:"downloads"`
	FileSize  int64             `json:"fileSize"`
}

// ModpackEnv describes where a pack file may be used.
type ModpackEnv struct {
	Client string `json:"client"`
	Server string `json:"server"`
}

// ClientIncluded reports whether the file should be installed on a client.
func (f ModpackFile) ClientIncluded() bool {
	if f.Env == nil {
		return true
	}
	return f.Env.Client != "unsupported"
}

func (f *ModpackFile) SHA1() string   { return f.Hashes["sha1"] }
func (f *ModpackFile) SHA512() string { return f.Hashes["sha512"] }

// MinecraftVersion returns the pack's target Minecraft version.
func (idx *ModpackIndex) MinecraftVersion() string {
	return idx.Dependencies["minecraft"]
}

// Loader resolves the pack's primary loader dependency. known covers all
// official loader keys supported by the shared artifact planner.
func (idx *ModpackIndex) Loader() (loaderType instances.LoaderType, loaderVersion, key string, supported bool) {
	for _, candidate := range []struct {
		key    string
		loader instances.LoaderType
	}{
		{"fabric-loader", instances.LoaderFabric},
		{"quilt-loader", instances.LoaderQuilt},
		{"forge", instances.LoaderType("forge")},
		{"neoforge", instances.LoaderType("neoforge")},
	} {
		if version, ok := idx.Dependencies[candidate.key]; ok && version != "" {
			supported = candidate.loader == instances.LoaderFabric || candidate.loader == instances.LoaderQuilt ||
				candidate.loader == instances.LoaderForge || candidate.loader == instances.LoaderNeoForge
			return candidate.loader, version, candidate.key, supported
		}
	}
	for key, version := range idx.Dependencies {
		if key == "minecraft" || version == "" {
			continue
		}
		switch key {
		case "fabric-loader", "quilt-loader", "forge", "neoforge":
			continue
		}
		return instances.LoaderType(key), version, key, false
	}
	return instances.LoaderVanilla, "", "", true
}

func validatePackPath(p string) error {
	if p == "" || strings.ContainsRune(p, 0) || strings.Contains(p, `\`) {
		return ErrValidation
	}
	if path.IsAbs(p) {
		return ErrValidation
	}
	clean := path.Clean(p)
	if clean != p || clean == "." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return ErrValidation
	}
	return nil
}

// ParseModpackIndex parses and validates a modpack manifest.
func ParseModpackIndex(r io.Reader) (*ModpackIndex, error) {
	var idx ModpackIndex
	if err := json.NewDecoder(r).Decode(&idx); err != nil {
		return nil, ErrValidation
	}
	if idx.FormatVersion != 1 {
		return nil, ErrValidation
	}
	if idx.Game != "" && idx.Game != "minecraft" {
		return nil, ErrValidation
	}
	if idx.MinecraftVersion() == "" {
		return nil, ErrValidation
	}
	for _, f := range idx.Files {
		if err := validatePackPath(f.Path); err != nil {
			return nil, ErrValidation
		}
		if len(f.Downloads) == 0 || f.Downloads[0] == "" {
			return nil, ErrValidation
		}
		if f.SHA1() == "" && f.SHA512() == "" {
			return nil, ErrValidation
		}
	}
	return &idx, nil
}

// ReadModpackIndex parses the manifest inside a .mrpack zip file.
func ReadModpackIndex(zipPath string) (*ModpackIndex, error) {
	zr, err := openSafeZip(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return readModpackIndexFromArchive(zr)
}

func readModpackIndexFromArchive(zr *zip.ReadCloser) (*ModpackIndex, error) {
	for _, f := range zr.File {
		if f.Name != "modrinth.index.json" {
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
		return ParseModpackIndex(rc)
	}
	return nil, ErrValidation
}
