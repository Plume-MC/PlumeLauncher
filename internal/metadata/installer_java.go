package metadata

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ErrJavaUnsupported is returned when a loader version (pinned or newest)
// cannot run on the selected Java because its bundled ASM is too old.
var ErrJavaUnsupported = errors.New("loader does not support the selected Java")

func installerASMVersion(detail *VersionDetail) string {
	for _, lib := range detail.Libraries {
		name := strings.SplitN(lib.Name, "@", 2)[0]
		parts := strings.Split(name, ":")
		if len(parts) == 3 && parts[0] == "org.ow2.asm" && parts[1] == "asm" {
			return parts[2]
		}
	}
	return ""
}

func installerSupportsJava(detail *VersionDetail, javaMajor int) bool {
	if javaMajor <= 0 {
		return true
	}
	asm := installerASMVersion(detail)
	if asm == "" {
		return true
	}
	maxMajor, ok := asmMaxJavaMajor(asm)
	if !ok {
		return true
	}
	return javaMajorToClassMajor(javaMajor) <= maxMajor
}

// ResolveForgeForJava resolves Forge for a selected Java major. When the
// pinned Forge version bundles an ASM too old for that Java, it falls back to
// the newest Forge version for the same game version whose ASM supports it.
func (c *Client) ResolveForgeForJava(ctx context.Context, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	return c.resolveInstallerForJava(ctx, "forge", gameVersion, loaderVersion, javaMajor)
}

// ResolveNeoForgeForJava is ResolveForgeForJava for NeoForge.
func (c *Client) ResolveNeoForgeForJava(ctx context.Context, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	return c.resolveInstallerForJava(ctx, "neoforge", gameVersion, loaderVersion, javaMajor)
}

func (c *Client) resolveInstallerForJava(ctx context.Context, loader, gameVersion, loaderVersion string, javaMajor int) (*VersionDetail, error) {
	resolve := func(v string) (*VersionDetail, error) {
		if loader == "neoforge" {
			return c.ResolveNeoForge(ctx, gameVersion, v)
		}
		return c.ResolveForge(ctx, gameVersion, v)
	}
	if javaMajor <= 0 {
		return resolve(loaderVersion)
	}
	detail, err := resolve(loaderVersion)
	if err != nil {
		return nil, err
	}
	if installerSupportsJava(detail, javaMajor) {
		return detail, nil
	}
	versions, err := c.installerLoaderVersions(ctx, loader, gameVersion)
	if err != nil || len(versions) == 0 {
		return nil, fmt.Errorf("%w: %s %s needs a newer Java than %d", ErrJavaUnsupported, loader, loaderVersion, javaMajor-1)
	}
	sorted := append([]string(nil), versions...)
	sort.SliceStable(sorted, func(i, j int) bool { return loaderVersionPreferred(sorted[i], sorted[j]) })
	newest := sorted[0]
	if newest != loaderVersion {
		newestDetail, err := resolve(newest)
		if err != nil {
			return nil, err
		}
		if installerSupportsJava(newestDetail, javaMajor) {
			return newestDetail, nil
		}
	}
	return nil, fmt.Errorf("%w: no %s version for Minecraft %s supports Java %d; use the Forge/NeoForge version that matches your Java or pick another Java", ErrJavaUnsupported, loader, gameVersion, javaMajor)
}

func (c *Client) installerLoaderVersions(ctx context.Context, loader, gameVersion string) ([]string, error) {
	if loader == "neoforge" {
		return c.NeoForgeLoaderVersions(ctx, gameVersion)
	}
	return c.ForgeLoaderVersions(ctx, gameVersion)
}

var _ = os.Stat
