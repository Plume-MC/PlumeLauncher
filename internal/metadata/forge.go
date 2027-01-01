package metadata

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"plumelauncher/internal/security"
)

const (
	forgeMavenMetadataURL = "https://maven.minecraftforge.net/net/minecraftforge/forge/maven-metadata.xml"
	forgePromotionsURL    = "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json"
	forgeMavenBaseURL     = "https://maven.minecraftforge.net/"
)

// ForgeInstallProfile represents install_profile.json inside a Forge installer JAR.
type ForgeInstallProfile struct {
	Spec       int                         `json:"spec"`
	Profile    string                      `json:"profile"`
	Version    string                      `json:"version"`
	Minecraft  string                      `json:"minecraft"`
	Data       map[string]ForgeProfileData `json:"data"`
	Processors []ForgeProcessor            `json:"processors"`
	Libraries  []Library                   `json:"libraries"`
}

type ForgeProfileData struct {
	Client string `json:"client"`
	Server string `json:"server"`
}

type ForgeProcessor struct {
	Sides     []string          `json:"sides,omitempty"`
	Jar       string            `json:"jar"`
	Classpath []string          `json:"classpath"`
	Args      []string          `json:"args"`
	Outputs   map[string]string `json:"outputs,omitempty"`
}

type mavenMetadataXML struct {
	Versioning struct {
		Versions struct {
			Version []string `xml:"version"`
		} `xml:"versions"`
	} `xml:"versioning"`
}

type forgePromotions struct {
	Promos map[string]string `json:"promos"`
}

func (c *Client) fetchForgeMavenVersions(ctx context.Context) ([]string, error) {
	cachePath := filepath.Join(c.cacheDir, "forge-maven-metadata.xml")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		raw, fetchErr := c.fetchText(ctx, forgeMavenMetadataURL)
		if fetchErr != nil {
			return nil, fmt.Errorf("fetch forge maven metadata: %w", fetchErr)
		}
		data = []byte(raw)
		_ = os.WriteFile(cachePath, data, 0o644)
	}
	var meta mavenMetadataXML
	if err := xml.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("parse forge maven metadata: %w", err)
	}
	return meta.Versioning.Versions.Version, nil
}

func (c *Client) fetchForgePromotions(ctx context.Context) map[string]string {
	cachePath := filepath.Join(c.cacheDir, "forge-promotions.json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		data, err = c.fetchURL(ctx, forgePromotionsURL)
		if err != nil {
			return nil
		}
		_ = os.WriteFile(cachePath, data, 0o644)
	}
	var promos forgePromotions
	if err := json.Unmarshal(data, &promos); err != nil {
		return nil
	}
	return promos.Promos
}

// splitForgeCoordinate splits a Forge Maven version like "1.20.1-47.3.0" into ("1.20.1", "47.3.0").
func splitForgeCoordinate(raw string) (mcVersion, forgeVersion string, ok bool) {
	idx := strings.IndexByte(raw, '-')
	if idx <= 0 || idx >= len(raw)-1 {
		return "", "", false
	}
	return raw[:idx], raw[idx+1:], true
}

// ForgeGameVersions lists Minecraft releases supported by official Forge metadata.
func (c *Client) ForgeGameVersions(ctx context.Context) ([]string, error) {
	return c.forgeSupportedGameVersions(ctx)
}

// ForgeLoaderVersions lists official Forge versions for a game version,
// putting recommended and latest first.
func (c *Client) ForgeLoaderVersions(ctx context.Context, gameVersion string) ([]string, error) {
	return c.forgeLoaderVersions(ctx, gameVersion)
}

func (c *Client) forgeSupportedGameVersions(ctx context.Context) ([]string, error) {
	all, err := c.fetchForgeMavenVersions(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	versions := make([]string, 0, 64)
	for _, entry := range all {
		mc, _, ok := splitForgeCoordinate(entry)
		if !ok || strings.Contains(mc, "_") || strings.Contains(mc, "pre") || strings.Contains(mc, "rc") {
			continue
		}
		if _, dup := seen[mc]; !dup {
			seen[mc] = struct{}{}
			versions = append(versions, mc)
		}
	}
	sortMCVersionsDesc(versions)
	return versions, nil
}

func (c *Client) forgeLoaderVersions(ctx context.Context, gameVersion string) ([]string, error) {
	if gameVersion == "" || strings.ContainsAny(gameVersion, `/\`) {
		return nil, fmt.Errorf("invalid game version %q", gameVersion)
	}
	all, err := c.fetchForgeMavenVersions(ctx)
	if err != nil {
		return nil, err
	}
	var versions []string
	seen := make(map[string]struct{})
	for _, entry := range all {
		mc, fv, ok := splitForgeCoordinate(entry)
		if !ok || mc != gameVersion {
			continue
		}
		if _, dup := seen[fv]; !dup {
			seen[fv] = struct{}{}
			versions = append(versions, fv)
		}
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("forge does not support Minecraft %s", gameVersion)
	}
	promos := c.fetchForgePromotions(ctx)
	recommended := promos[gameVersion+"-recommended"]
	latest := promos[gameVersion+"-latest"]
	sort.SliceStable(versions, func(i, j int) bool {
		a, b := versions[i], versions[j]
		if a == recommended && b != recommended {
			return true
		}
		if b == recommended && a != recommended {
			return false
		}
		if a == latest && b != latest {
			return true
		}
		if b == latest && a != latest {
			return false
		}
		return loaderVersionPreferred(a, b)
	})
	return versions, nil
}

// ForgeInstallerURL returns the official Forge installer JAR URL for a game and Forge version.
func ForgeInstallerURL(gameVersion, forgeVersion string) string {
	full := gameVersion + "-" + forgeVersion
	return fmt.Sprintf("%snet/minecraftforge/forge/%s/forge-%s-installer.jar", forgeMavenBaseURL, full, full)
}

// InstallerCachePath returns the local path for a cached Forge/NeoForge installer JAR.
func (c *Client) InstallerCachePath(loader, gameVersion, loaderVersion string) string {
	safe := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(loader + "-" + gameVersion + "-" + loaderVersion)
	return filepath.Join(c.cacheDir, safe+"-installer.jar")
}

// ResolveForge downloads/caches the official Forge installer JAR, extracts its
// version metadata and install profile, and merges it with Mojang metadata.
func (c *Client) ResolveForge(ctx context.Context, gameVersion, loaderVersion string) (*VersionDetail, error) {
	if loaderVersion == "" {
		versions, err := c.forgeLoaderVersions(ctx, gameVersion)
		if err != nil {
			return nil, err
		}
		loaderVersion = versions[0]
	}
	installerURL := ForgeInstallerURL(gameVersion, loaderVersion)
	return c.resolveInstallerLoader(ctx, "forge", gameVersion, loaderVersion, installerURL, forgeMavenBaseURL)
}

func (c *Client) resolveInstallerLoader(ctx context.Context, loader, gameVersion, loaderVersion, installerURL, defaultMaven string) (*VersionDetail, error) {
	if err := security.ValidateArtifactURL(installerURL); err != nil {
		return nil, fmt.Errorf("validate %s installer URL: %w", loader, err)
	}
	installerPath := c.InstallerCachePath(loader, gameVersion, loaderVersion)
	if _, err := os.Stat(installerPath); err != nil {
		if err := c.downloadVerified(ctx, installerURL, installerPath); err != nil {
			return nil, fmt.Errorf("download %s installer: %w", loader, err)
		}
	}
	detail, profile, err := parseInstallerJAR(installerPath, defaultMaven)
	if err != nil {
		return nil, fmt.Errorf("parse %s installer: %w", loader, err)
	}
	if detail.Jar == "" {
		detail.Jar = gameVersion
	}
	base, err := c.ResolveVersionChain(ctx, gameVersion)
	if err != nil {
		return nil, err
	}
	merged := MergeVersions(detail, base)
	if profile != nil && len(profile.Libraries) > 0 {
		seen := make(map[string]struct{}, len(merged.Libraries)+len(profile.Libraries))
		for _, existing := range merged.Libraries {
			if existing.Name != "" {
				seen[existing.Name] = struct{}{}
			}
		}
		for _, lib := range profile.Libraries {
			normalizeLibraryURL(&lib, defaultMaven)
			if lib.Downloads != nil && lib.Downloads.Artifact.URL != "" {
				if _, exists := seen[lib.Name]; !exists {
					seen[lib.Name] = struct{}{}
					merged.ProcessorLibraries = append(merged.ProcessorLibraries, lib)
				}
			}
		}
	}
	return merged, nil
}

func parseInstallerJAR(installerPath, defaultMaven string) (*VersionDetail, *ForgeInstallProfile, error) {
	zr, err := zip.OpenReader(installerPath)
	if err != nil {
		return nil, nil, fmt.Errorf("open installer zip: %w", err)
	}
	defer zr.Close()

	var profileData, versionData []byte
	for _, f := range zr.File {
		switch strings.TrimPrefix(f.Name, "/") {
		case "install_profile.json":
			profileData, err = readZipFile(f)
			if err != nil {
				return nil, nil, err
			}
		case "version.json":
			versionData, err = readZipFile(f)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	var profile *ForgeInstallProfile
	if len(profileData) > 0 {
		var p ForgeInstallProfile
		if err := json.Unmarshal(profileData, &p); err != nil {
			return nil, nil, fmt.Errorf("unmarshal install_profile.json: %w", err)
		}
		profile = &p
	}
	var detail VersionDetail
	if len(versionData) > 0 {
		if err := json.Unmarshal(versionData, &detail); err != nil {
			return nil, nil, fmt.Errorf("unmarshal version.json: %w", err)
		}
	} else {
		return nil, nil, fmt.Errorf("installer jar missing version.json")
	}
	for i := range detail.Libraries {
		normalizeLibraryURL(&detail.Libraries[i], defaultMaven)
	}
	return &detail, profile, nil
}

func normalizeLibraryURL(lib *Library, defaultMaven string) {
	relPath := ResolveMavenPath(lib.Name)
	if relPath == "" {
		return
	}
	if lib.Downloads == nil {
		base := lib.URL
		if base == "" {
			base = defaultMaven
		}
		lib.Downloads = &LibraryDownloads{Artifact: DownloadInfo{Path: relPath, URL: strings.TrimRight(base, "/") + "/" + relPath}}
		return
	}
	if lib.Downloads.Artifact.Path == "" {
		lib.Downloads.Artifact.Path = relPath
	}
	if lib.Downloads.Artifact.URL == "" && lib.URL != "" {
		lib.Downloads.Artifact.URL = strings.TrimRight(lib.URL, "/") + "/" + lib.Downloads.Artifact.Path
	}
}

func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// downloadVerified downloads rawURL to destPath and verifies the Maven .sha1
// sidecar before committing atomically.
func (c *Client) downloadVerified(ctx context.Context, rawURL, destPath string) error {
	sidecar, err := c.fetchText(ctx, rawURL+".sha1")
	if err != nil {
		return fmt.Errorf("fetch checksum: %w", err)
	}
	want := strings.ToLower(strings.TrimSpace(sidecar))
	if idx := strings.IndexAny(want, " \t\r\n"); idx >= 0 {
		want = want[:idx]
	}
	if len(want) != 40 {
		return fmt.Errorf("invalid checksum")
	}
	if _, err := hex.DecodeString(want); err != nil {
		return fmt.Errorf("invalid checksum")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, rawURL)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmpPath := destPath + ".part"
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	h := sha1.New()
	if _, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(resp.Body, 512<<20)); err != nil {
		out.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("installer checksum mismatch")
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return err
	}
	return os.WriteFile(destPath+".sha1", []byte(want+"\n"), 0o644)
}

func sortMCVersionsDesc(versions []string) {
	sort.SliceStable(versions, func(i, j int) bool {
		return compareMCVersionsDesc(versions[i], versions[j])
	})
}

// compareMCVersionsDesc sorts Minecraft versions descending.
func compareMCVersionsDesc(a, b string) bool {
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	for i := 0; i < len(ap) && i < len(bp); i++ {
		ai, aErr := strconv.Atoi(ap[i])
		bi, bErr := strconv.Atoi(bp[i])
		if aErr != nil || bErr != nil {
			if ap[i] != bp[i] {
				return ap[i] > bp[i]
			}
			continue
		}
		if ai != bi {
			return ai > bi
		}
	}
	if len(ap) != len(bp) {
		return len(ap) > len(bp)
	}
	return a > b
}

var _ = bytes.MinRead
