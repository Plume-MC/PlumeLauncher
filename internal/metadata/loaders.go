package metadata

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	fabricLoaderURL       = "https://meta.fabricmc.net/v2/versions/loader/"
	quiltLoaderURL        = "https://meta.quiltmc.org/v3/versions/loader/"
	legacyFabricLoaderURL = "https://meta.legacyfabric.net/v2/versions/loader/"
	fabricGameURL         = "https://meta.fabricmc.net/v2/versions/game"
	quiltGameURL          = "https://meta.quiltmc.org/v3/versions/game"
	legacyFabricGameURL   = "https://meta.legacyfabric.net/v2/versions/game"
	fabricMavenURL        = "https://maven.fabricmc.net/"
	quiltMavenURL         = "https://maven.quiltmc.org/repository/release/"
	legacyFabricMavenURL  = "https://maven.legacyfabric.net/"
)

type loaderMetadata struct {
	Loader       loaderArtifact     `json:"loader"`
	Intermediary loaderArtifact     `json:"intermediary"`
	Hashed       loaderArtifact     `json:"hashed"`
	LauncherMeta loaderLauncherMeta `json:"launcherMeta"`
}

type loaderGameVersion struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

type loaderArtifact struct {
	Maven    string `json:"maven"`
	Version  string `json:"version"`
	Stable   bool   `json:"stable"`
	FileSize int64  `json:"file_size"`
	Hashes   struct {
		SHA1 string `json:"sha1"`
	} `json:"hashes"`
}

type loaderLauncherMeta struct {
	Libraries map[string][]loaderLibrary `json:"libraries"`
	MainClass loaderMainClass            `json:"mainClass"`
}

type loaderMainClass struct{ Client string }

func (m *loaderMainClass) UnmarshalJSON(data []byte) error {
	var client string
	if err := json.Unmarshal(data, &client); err == nil {
		m.Client = client
		return nil
	}
	var classes struct {
		Client string `json:"client"`
	}
	if err := json.Unmarshal(data, &classes); err != nil {
		return err
	}
	m.Client = classes.Client
	return nil
}

type loaderLibrary struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
	SHA1 string `json:"sha1"`
}

// ResolveFabric merges the current Fabric launcher metadata with Mojang metadata.
func (c *Client) ResolveFabric(ctx context.Context, gameVersion, loaderVersion string) (*VersionDetail, error) {
	return c.resolveLoader(ctx, "fabric", gameVersion, loaderVersion, fabricLoaderURL, fabricMavenURL)
}

// ResolveQuilt merges the current Quilt launcher metadata with Mojang metadata.
func (c *Client) ResolveQuilt(ctx context.Context, gameVersion, loaderVersion string) (*VersionDetail, error) {
	return c.resolveLoader(ctx, "quilt", gameVersion, loaderVersion, quiltLoaderURL, quiltMavenURL)
}

// ResolveLegacyFabric merges Legacy Fabric launcher metadata with Mojang metadata.
func (c *Client) ResolveLegacyFabric(ctx context.Context, gameVersion, loaderVersion string) (*VersionDetail, error) {
	return c.resolveLoader(ctx, "legacyfabric", gameVersion, loaderVersion, legacyFabricLoaderURL, legacyFabricMavenURL)
}

// ResolveLegacyFabricForJava is ResolveLegacyFabric with the Java-aware
// loader fallback used by Fabric and Quilt.
func (c *Client) ResolveLegacyFabricForJava(ctx context.Context, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	return c.resolveLoaderForJava(ctx, "legacyfabric", gameVersion, loaderVersion, javaMajor, legacyFabricLoaderURL, legacyFabricMavenURL)
}

// ResolveFabricForJava is ResolveFabric for a selected Java major. When the
// pinned loader cannot read that Java's classfiles (its bundled ASM is too
// old), the newest loader version whose ASM can is resolved instead; the
// returned VersionDetail.ID carries the effective loader version.
func (c *Client) ResolveFabricForJava(ctx context.Context, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	return c.resolveLoaderForJava(ctx, "fabric", gameVersion, loaderVersion, javaMajor, fabricLoaderURL, fabricMavenURL)
}

// ResolveQuiltForJava is ResolveQuiltForJava for Quilt; see ResolveFabricForJava.
func (c *Client) ResolveQuiltForJava(ctx context.Context, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	return c.resolveLoaderForJava(ctx, "quilt", gameVersion, loaderVersion, javaMajor, quiltLoaderURL, quiltMavenURL)
}

func (c *Client) resolveLoaderForJava(ctx context.Context, loader, gameVersion, requestedVersion string, javaMajor int, endpoint, mavenURL string) (*VersionDetail, error) {
	if javaMajor <= 0 {
		return c.resolveLoader(ctx, loader, gameVersion, requestedVersion, endpoint, mavenURL)
	}
	versions, err := c.loaderMetadata(ctx, loader, gameVersion, endpoint)
	if err != nil {
		return nil, err
	}
	effective := requestedVersion
	if requestedVersion != "" {
		if pinned := findLoaderMetadata(versions, requestedVersion); pinned != nil && !loaderSupportsJava(*pinned, javaMajor) {
			if newer := newestLoaderSupportingJava(versions, javaMajor); newer != nil {
				effective = newer.Loader.Version
			}
		}
	}
	return c.resolveLoader(ctx, loader, gameVersion, effective, endpoint, mavenURL)
}

func findLoaderMetadata(versions []loaderMetadata, version string) *loaderMetadata {
	for i := range versions {
		if versions[i].Loader.Version == version {
			return &versions[i]
		}
	}
	return nil
}

// newestLoaderSupportingJava returns the preferred loader metadata whose
// bundled ASM can read javaMajor's classfiles, or nil when none can.
func newestLoaderSupportingJava(versions []loaderMetadata, javaMajor int) *loaderMetadata {
	var best *loaderMetadata
	for i := range versions {
		if !loaderSupportsJava(versions[i], javaMajor) {
			continue
		}
		if best == nil || loaderMetadataPreferred(versions[i], *best) {
			best = &versions[i]
		}
	}
	return best
}

// loaderSupportsJava reports whether the loader's bundled ASM can read
// classfiles produced for javaMajor. Loaders without an ASM library in
// their metadata are treated as supporting any Java.
func loaderSupportsJava(m loaderMetadata, javaMajor int) bool {
	asm := loaderASMVersion(m)
	if asm == "" {
		return true
	}
	maxMajor, ok := asmMaxJavaMajor(asm)
	if !ok {
		return true
	}
	return javaMajorToClassMajor(javaMajor) <= maxMajor
}

func loaderASMVersion(m loaderMetadata) string {
	for _, scope := range []string{"common", "client"} {
		for _, lib := range m.LauncherMeta.Libraries[scope] {
			parts := strings.Split(lib.Name, ":")
			if len(parts) == 3 && parts[0] == "org.ow2.asm" && parts[1] == "asm" {
				return parts[2]
			}
		}
	}
	return ""
}

func javaMajorToClassMajor(javaMajor int) int {
	if javaMajor >= 1 {
		return javaMajor + 44
	}
	return 0
}

// asmMaxJavaMajor maps an ASM release to the newest Java classfile major
// it can read (ASM 9.6 reads up to 66 = Java 22; 9.8 up to 69 = Java 25).
// Verified empirically against each ASM jar's ClassReader accept limit.
// Releases outside the table are unbounded.
func asmMaxJavaMajor(asm string) (int, bool) {
	parts := strings.Split(asm, ".")
	minor, err := strconv.Atoi(parts[1])
	if err != nil || len(parts) < 2 {
		return 0, false
	}
	switch {
	case minor <= 3:
		return 59, true
	case minor == 4:
		return 64, true
	case minor == 5:
		return 65, true
	case minor == 6:
		return 66, true
	case minor == 7:
		patch := 0
		if len(parts) > 2 {
			patch, _ = strconv.Atoi(parts[2])
		}
		if patch >= 1 {
			return 68, true
		}
		return 67, true
	case minor == 8:
		return 69, true
	case minor == 9:
		return 70, true
	case minor == 10:
		return 71, true
	case minor == 11:
		return 72, true
	default:
		return 0, false
	}
}

// LoaderVersions returns the loader versions available for a Minecraft release.
func (c *Client) LoaderVersions(ctx context.Context, loader, gameVersion string) ([]string, error) {
	var endpoint string
	switch loader {
	case "fabric":
		endpoint = fabricLoaderURL
	case "quilt":
		endpoint = quiltLoaderURL
	case "legacyfabric":
		endpoint = legacyFabricLoaderURL
	default:
		return nil, fmt.Errorf("unsupported loader %q", loader)
	}
	metadata, err := c.loaderMetadata(ctx, loader, gameVersion, endpoint)
	if err != nil {
		return nil, err
	}
	versions := make([]string, 0, len(metadata))
	seen := make(map[string]struct{}, len(metadata))
	for _, source := range metadata {
		if source.Loader.Version == "" {
			continue
		}
		if _, ok := seen[source.Loader.Version]; !ok {
			versions = append(versions, source.Loader.Version)
			seen[source.Loader.Version] = struct{}{}
		}
	}
	sort.SliceStable(versions, func(i, j int) bool {
		return loaderVersionPreferred(versions[i], versions[j])
	})
	return versions, nil
}

// SupportedLoaderVersions returns stable Minecraft releases published by the loader itself.
func (c *Client) SupportedLoaderVersions(ctx context.Context, loader string) ([]string, error) {
	switch loader {
	case "fabric":
		return c.loaderGameVersions(ctx, loader, fabricGameURL)
	case "quilt":
		return c.loaderGameVersions(ctx, loader, quiltGameURL)
	case "legacyfabric":
		return c.loaderGameVersions(ctx, loader, legacyFabricGameURL)
	default:
		return nil, fmt.Errorf("unsupported loader %q", loader)
	}
}

func (c *Client) loaderGameVersions(ctx context.Context, loader, endpoint string) ([]string, error) {
	cachePath := filepath.Join(c.cacheDir, loader+"-game-versions.json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		data, err = c.fetchURL(ctx, endpoint)
		if err != nil {
			return nil, fmt.Errorf("fetch %s game versions: %w", loader, err)
		}
		_ = os.WriteFile(cachePath, data, 0o644)
	}
	var games []loaderGameVersion
	if err := json.Unmarshal(data, &games); err != nil {
		return nil, fmt.Errorf("unmarshal %s game versions: %w", loader, err)
	}
	versions := make([]string, 0, len(games))
	for _, game := range games {
		if game.Stable {
			versions = append(versions, game.Version)
		}
	}
	return versions, nil
}

func (c *Client) resolveLoader(ctx context.Context, loader, gameVersion, requestedVersion, endpoint, mavenURL string) (*VersionDetail, error) {
	versions, err := c.loaderMetadata(ctx, loader, gameVersion, endpoint)
	if err != nil {
		return nil, err
	}
	base, err := c.ResolveVersionChain(ctx, gameVersion)
	if err != nil {
		return nil, err
	}
	source := stableLoaderVersion(versions)
	if requestedVersion != "" {
		found := false
		for _, version := range versions {
			if version.Loader.Version == requestedVersion {
				source = version
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%s loader %s is unavailable for Minecraft %s", loader, requestedVersion, gameVersion)
		}
	}
	detail := loaderVersion(loader, gameVersion, source, mavenURL)
	if err := c.backfillLoaderSHA1(ctx, detail); err != nil {
		return nil, err
	}
	return MergeVersions(detail, base), nil
}

// backfillLoaderSHA1 resolves Maven .sha1 sidecars for every loader library,
// including launcherMeta libraries that ship without integrity metadata
// (e.g. Quilt). Fail-fast: a missing sidecar aborts resolution.
func (c *Client) backfillLoaderSHA1(ctx context.Context, detail *VersionDetail) error {
	for i := range detail.Libraries {
		if err := c.resolveArtifactSHA1(ctx, &detail.Libraries[i]); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) resolveArtifactSHA1(ctx context.Context, library *Library) error {
	if library.Downloads == nil || library.Downloads.Artifact.URL == "" {
		return nil
	}
	url := library.Downloads.Artifact.URL + ".sha1"
	sha1, err := c.fetchText(ctx, url)
	if err != nil {
		return fmt.Errorf("fetch %s checksum %s: %w", library.Name, url, err)
	}
	sha1 = strings.TrimSpace(sha1)
	if len(sha1) != 40 {
		return fmt.Errorf("invalid SHA-1 for %s (%s)", library.Name, url)
	}
	if _, err := hex.DecodeString(sha1); err != nil {
		return fmt.Errorf("invalid SHA-1 for %s (%s)", library.Name, url)
	}
	library.Downloads.Artifact.SHA1 = sha1
	return nil
}

func stableLoaderVersion(versions []loaderMetadata) loaderMetadata {
	if len(versions) == 0 {
		return loaderMetadata{}
	}
	best := versions[0]
	for _, version := range versions[1:] {
		if loaderMetadataPreferred(version, best) {
			best = version
		}
	}
	return best
}

func loaderMetadataPreferred(a, b loaderMetadata) bool {
	aStable := a.Loader.Stable || !strings.Contains(a.Loader.Version, "-")
	bStable := b.Loader.Stable || !strings.Contains(b.Loader.Version, "-")
	if aStable != bStable {
		return aStable
	}
	return loaderVersionPreferred(a.Loader.Version, b.Loader.Version)
}

func loaderVersionPreferred(a, b string) bool {
	aStable := !strings.Contains(a, "-")
	bStable := !strings.Contains(b, "-")
	if aStable != bStable {
		return aStable
	}

	aCore := strings.SplitN(a, "-", 2)[0]
	bCore := strings.SplitN(b, "-", 2)[0]
	aParts := strings.Split(aCore, ".")
	bParts := strings.Split(bCore, ".")
	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		aPart, aErr := strconv.Atoi(aParts[i])
		bPart, bErr := strconv.Atoi(bParts[i])
		if aErr != nil || bErr != nil || aPart != bPart {
			if aErr != nil || bErr != nil {
				return a > b
			}
			return aPart > bPart
		}
	}
	if len(aParts) != len(bParts) {
		return len(aParts) > len(bParts)
	}

	aSuffix := strings.TrimPrefix(a, aCore)
	bSuffix := strings.TrimPrefix(b, bCore)
	if aSuffix == bSuffix {
		return a > b
	}
	return compareLoaderPrerelease(aSuffix, bSuffix) > 0
}

func compareLoaderPrerelease(a, b string) int {
	aParts := strings.Split(strings.TrimPrefix(a, "-"), ".")
	bParts := strings.Split(strings.TrimPrefix(b, "-"), ".")
	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		if aParts[i] == bParts[i] {
			continue
		}
		aPart, aErr := strconv.Atoi(aParts[i])
		bPart, bErr := strconv.Atoi(bParts[i])
		if aErr == nil && bErr == nil {
			if aPart != bPart {
				return aPart - bPart
			}
			continue
		}
		if aErr == nil {
			return -1
		}
		if bErr == nil {
			return 1
		}
		if aParts[i] < bParts[i] {
			return -1
		}
		return 1
	}
	return len(aParts) - len(bParts)
}

// SupportsLoaderVersion reports whether the official loader metadata lists a game version.
func (c *Client) SupportsLoaderVersion(ctx context.Context, loader, gameVersion string) (bool, error) {
	switch loader {
	case "fabric":
		_, err := c.loaderMetadata(ctx, loader, gameVersion, fabricLoaderURL)
		return err == nil, err
	case "quilt":
		_, err := c.loaderMetadata(ctx, loader, gameVersion, quiltLoaderURL)
		return err == nil, err
	case "legacyfabric":
		_, err := c.loaderMetadata(ctx, loader, gameVersion, legacyFabricLoaderURL)
		return err == nil, err
	default:
		return false, fmt.Errorf("unsupported loader %q", loader)
	}
}

func (c *Client) loaderMetadata(ctx context.Context, loader, gameVersion, endpoint string) ([]loaderMetadata, error) {
	if gameVersion == "" || strings.ContainsAny(gameVersion, `/\\`) {
		return nil, fmt.Errorf("invalid game version %q", gameVersion)
	}
	cachePath := filepath.Join(c.cacheDir, loader+"-"+gameVersion+".json")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		data, err = c.fetchURL(ctx, endpoint+gameVersion)
		if err != nil {
			return nil, fmt.Errorf("fetch %s metadata: %w", loader, err)
		}
		_ = os.WriteFile(cachePath, data, 0o644)
	}
	var versions []loaderMetadata
	if err := json.Unmarshal(data, &versions); err != nil {
		return nil, fmt.Errorf("unmarshal %s metadata: %w", loader, err)
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("%s does not support Minecraft %s", loader, gameVersion)
	}
	return versions, nil
}

func loaderVersion(loader, gameVersion string, source loaderMetadata, mavenURL string) *VersionDetail {
	loaderMaven := mavenURL
	if strings.HasPrefix(source.Loader.Maven, "net.fabricmc:") {
		loaderMaven = fabricMavenURL
	} else if strings.HasPrefix(source.Loader.Maven, "net.legacyfabric:") {
		loaderMaven = legacyFabricMavenURL
	}
	libraries := []Library{loaderLibraryArtifact(source.Loader, loaderMaven)}
	if source.Intermediary.Maven != "" {
		intermediaryMaven := fabricMavenURL
		if loader == "legacyfabric" || strings.HasPrefix(source.Intermediary.Maven, "net.legacyfabric:") {
			intermediaryMaven = legacyFabricMavenURL
		}
		libraries = append(libraries, loaderLibraryArtifact(source.Intermediary, intermediaryMaven))
	}
	version := &VersionDetail{
		ID:        loader + "-loader-" + source.Loader.Version + "-" + gameVersion,
		Jar:       gameVersion,
		MainClass: source.LauncherMeta.MainClass.Client,
		Libraries: libraries,
	}
	if source.Hashed.Maven != "" {
		version.Libraries = append(version.Libraries, loaderLibraryArtifact(source.Hashed, mavenURL))
	}
	for _, scope := range []string{"client", "common"} {
		for _, library := range source.LauncherMeta.Libraries[scope] {
			version.Libraries = append(version.Libraries, loaderLibraryFromMetadata(library))
		}
	}
	return version
}

func loaderLibraryArtifact(source loaderArtifact, mavenURL string) Library {
	return loaderLibraryFromMetadata(loaderLibrary{Name: source.Maven, URL: mavenURL, Size: source.FileSize, SHA1: source.Hashes.SHA1})
}

func loaderLibraryFromMetadata(source loaderLibrary) Library {
	path := ResolveMavenPath(source.Name)
	return Library{
		Name: source.Name,
		Downloads: &LibraryDownloads{Artifact: DownloadInfo{
			URL: strings.TrimRight(source.URL, "/") + "/" + path, Path: path, Size: source.Size, SHA1: source.SHA1,
		}},
	}
}
