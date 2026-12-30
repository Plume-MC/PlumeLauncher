package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	neoForgeVersionsURL       = "https://maven.neoforged.net/api/maven/versions/releases/net/neoforged/neoforge"
	neoForgeLegacyVersionsURL = "https://maven.neoforged.net/api/maven/versions/releases/net/neoforged/forge"
	neoForgeMavenBaseURL      = "https://maven.neoforged.net/releases/"
)

type neoForgeVersionList struct {
	Versions []string `json:"versions"`
}

// NeoForgeMCVersion derives the Minecraft game version from a NeoForge
// version string. Legacy 1.20.1 ("1.20.1-47.1.106"), pre-2026 ("21.1.90" →
// "1.21.1"), and 2026+ ("26.4.1.5-beta" → "26.4.1").
func NeoForgeMCVersion(neoVersion string) (string, bool) {
	if strings.HasPrefix(neoVersion, "1.20.1-") {
		return "1.20.1", true
	}
	core := strings.SplitN(neoVersion, "-", 2)[0]
	parts := strings.Split(core, ".")
	if len(parts) < 3 {
		return "", false
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major <= 0 {
		return "", false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return "", false
	}
	if major >= 26 {
		patch, pErr := strconv.Atoi(parts[2])
		if pErr != nil || patch < 0 {
			return "", false
		}
		if patch == 0 {
			return fmt.Sprintf("%d.%d", major, minor), true
		}
		return fmt.Sprintf("%d.%d.%d", major, minor, patch), true
	}
	if minor == 0 {
		return fmt.Sprintf("1.%d", major), true
	}
	return fmt.Sprintf("1.%d.%d", major, minor), true
}

func (c *Client) fetchNeoForgeVersions(ctx context.Context) (modern []string, legacy []string, err error) {
	cacheModern := filepath.Join(c.cacheDir, "neoforge-versions.json")
	data, readErr := os.ReadFile(cacheModern)
	if readErr != nil {
		data, err = c.fetchURL(ctx, neoForgeVersionsURL)
		if err != nil {
			return nil, nil, fmt.Errorf("fetch neoforge versions: %w", err)
		}
		_ = os.WriteFile(cacheModern, data, 0o644)
	}
	var list neoForgeVersionList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, nil, fmt.Errorf("unmarshal neoforge versions: %w", err)
	}
	modern = list.Versions

	cacheLegacy := filepath.Join(c.cacheDir, "neoforge-legacy-versions.json")
	legacyData, lReadErr := os.ReadFile(cacheLegacy)
	if lReadErr != nil {
		if fetched, fErr := c.fetchURL(ctx, neoForgeLegacyVersionsURL); fErr == nil {
			legacyData = fetched
			_ = os.WriteFile(cacheLegacy, fetched, 0o644)
		}
	}
	if len(legacyData) > 0 {
		var legacyList neoForgeVersionList
		if json.Unmarshal(legacyData, &legacyList) == nil {
			legacy = legacyList.Versions
		}
	}
	return modern, legacy, nil
}

// NeoForgeGameVersions lists Minecraft releases supported by official
// NeoForge metadata.
func (c *Client) NeoForgeGameVersions(ctx context.Context) ([]string, error) {
	modern, legacy, err := c.fetchNeoForgeVersions(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	versions := make([]string, 0, 32)
	for _, v := range modern {
		mc, ok := NeoForgeMCVersion(v)
		if !ok {
			continue
		}
		if _, dup := seen[mc]; !dup {
			seen[mc] = struct{}{}
			versions = append(versions, mc)
		}
	}
	for _, v := range legacy {
		if strings.HasPrefix(v, "1.20.1-") {
			if _, dup := seen["1.20.1"]; !dup {
				seen["1.20.1"] = struct{}{}
				versions = append(versions, "1.20.1")
			}
			break
		}
	}
	sortMCVersionsDesc(versions)
	return versions, nil
}

// NeoForgeLoaderVersions lists official NeoForge versions for a game version.
func (c *Client) NeoForgeLoaderVersions(ctx context.Context, gameVersion string) ([]string, error) {
	if gameVersion == "" || strings.ContainsAny(gameVersion, `/\`) {
		return nil, fmt.Errorf("invalid game version %q", gameVersion)
	}
	modern, legacy, err := c.fetchNeoForgeVersions(ctx)
	if err != nil {
		return nil, err
	}
	var versions []string
	seen := make(map[string]struct{})
	if gameVersion == "1.20.1" {
		for _, v := range legacy {
			if !strings.HasPrefix(v, "1.20.1-") {
				continue
			}
			if _, dup := seen[v]; !dup {
				seen[v] = struct{}{}
				versions = append(versions, v)
			}
		}
	} else {
		for _, v := range modern {
			mc, ok := NeoForgeMCVersion(v)
			if !ok || mc != gameVersion {
				continue
			}
			if _, dup := seen[v]; !dup {
				seen[v] = struct{}{}
				versions = append(versions, v)
			}
		}
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("neoforge does not support Minecraft %s", gameVersion)
	}
	sort.SliceStable(versions, func(i, j int) bool {
		return loaderVersionPreferred(versions[i], versions[j])
	})
	return versions, nil
}

// NeoForgeInstallerURL returns the official NeoForge installer JAR URL.
func NeoForgeInstallerURL(gameVersion, neoVersion string) string {
	if gameVersion == "1.20.1" || strings.HasPrefix(neoVersion, "1.20.1-") {
		full := neoVersion
		if !strings.HasPrefix(full, "1.20.1-") {
			full = "1.20.1-" + full
		}
		return fmt.Sprintf("%snet/neoforged/forge/%s/forge-%s-installer.jar", neoForgeMavenBaseURL, full, full)
	}
	return fmt.Sprintf("%snet/neoforged/neoforge/%s/neoforge-%s-installer.jar", neoForgeMavenBaseURL, neoVersion, neoVersion)
}

// Legacy NeoForge 1.20.1 coordinates are published as "1.20.1-<ver>".
func normalizeNeoForgeLoaderVersion(gameVersion, loaderVersion string) string {
	if gameVersion == "1.20.1" && !strings.HasPrefix(loaderVersion, "1.20.1-") {
		return "1.20.1-" + loaderVersion
	}
	return loaderVersion
}

// ResolveNeoForge fetches/caches the official NeoForge installer JAR, extracts
// its own version metadata and install profile, and merges it with Mojang data.
func (c *Client) ResolveNeoForge(ctx context.Context, gameVersion, loaderVersion string) (*VersionDetail, error) {
	if loaderVersion == "" {
		versions, err := c.NeoForgeLoaderVersions(ctx, gameVersion)
		if err != nil {
			return nil, err
		}
		loaderVersion = versions[0]
	}
	loaderVersion = normalizeNeoForgeLoaderVersion(gameVersion, loaderVersion)
	installerURL := NeoForgeInstallerURL(gameVersion, loaderVersion)
	return c.resolveInstallerLoader(ctx, "neoforge", gameVersion, loaderVersion, installerURL, neoForgeMavenBaseURL)
}
