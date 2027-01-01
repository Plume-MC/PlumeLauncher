package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		if upgraded, upErr := c.upgradeInstallerASM(ctx, newestDetail, javaMajor); upErr == nil {
			return upgraded, nil
		}
	}
	// No loader build with a newer bundled ASM exists for this game
	// version: upgrade the ASM modules in the launch profile instead so the
	// JDK stays a minimum requirement (e.g. NeoForge 1.20.1 on Java 25).
	if upgraded, upErr := c.upgradeInstallerASM(ctx, detail, javaMajor); upErr == nil {
		return upgraded, nil
	}
	return nil, fmt.Errorf("%w: no %s version for Minecraft %s supports Java %d; use the Forge/NeoForge version that matches your Java or pick another Java", ErrJavaUnsupported, loader, gameVersion, javaMajor)
}

const asmUpgradeVersion = "9.10.1"
const asmUpgradeBaseURL = "https://maven.neoforged.net/releases/"

// upgradeInstallerASM replaces the ASM modules pinned by an installer
// profile with a Java-compatible release served by the official NeoForge
// Maven host, and rewrites the module path arguments that name them.
func (c *Client) upgradeInstallerASM(ctx context.Context, detail *VersionDetail, javaMajor int) (*VersionDetail, error) {
	repl := map[string]string{}
	changed := false
	replaceLibs := func(libs []Library) error {
		for i := range libs {
			base := strings.SplitN(libs[i].Name, "@", 2)[0]
			parts := strings.Split(base, ":")
			if len(parts) != 3 || parts[0] != "org.ow2.asm" {
				continue
			}
			oldRel := ResolveMavenPath(base)
			newName := "org.ow2.asm:" + parts[1] + ":" + asmUpgradeVersion
			newRel := ResolveMavenPath(newName)
			if oldRel == "" || newRel == "" {
				continue
			}
			lib := &libs[i]
			lib.Name = newName
			if lib.Downloads == nil {
				lib.Downloads = &LibraryDownloads{}
			}
			lib.Downloads.Artifact = DownloadInfo{URL: asmUpgradeBaseURL + newRel, Path: newRel}
			if err := c.resolveArtifactSHA1(ctx, lib); err != nil {
				return err
			}
			repl[oldRel] = newRel
			changed = true
		}
		return nil
	}
	if err := replaceLibs(detail.Libraries); err != nil {
		return nil, err
	}
	if !changed {
		return nil, fmt.Errorf("no ASM libraries to upgrade")
	}
	if detail.Arguments != nil {
		rewriteArgs := func(args []Argument) {
			for i := range args {
				a := &args[i]
				if a.Conditional != nil {
					var vals []string
					if err := jsonUnmarshalArgumentValues(a.Conditional.Value, &vals); err == nil {
						for j := range vals {
							vals[j] = replaceASMPaths(vals[j], repl)
						}
						if raw, err := jsonMarshalCompact(vals); err == nil {
							a.Conditional.Value = raw
						}
					}
					continue
				}
				a.StringValue = replaceASMPaths(a.StringValue, repl)
			}
		}
		rewriteArgs(detail.Arguments.JVM)
		rewriteArgs(detail.Arguments.Game)
	}
	if !installerSupportsJava(detail, javaMajor) {
		return nil, fmt.Errorf("ASM upgrade did not cover Java %d", javaMajor)
	}
	return detail, nil
}

func replaceASMPaths(value string, repl map[string]string) string {
	for oldRel, newRel := range repl {
		value = strings.ReplaceAll(value, oldRel, newRel)
	}
	return value
}

func (c *Client) installerLoaderVersions(ctx context.Context, loader, gameVersion string) ([]string, error) {
	if loader == "neoforge" {
		return c.NeoForgeLoaderVersions(ctx, gameVersion)
	}
	return c.ForgeLoaderVersions(ctx, gameVersion)
}

func jsonUnmarshalArgumentValues(raw json.RawMessage, out *[]string) error {
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		*out = []string{single}
		return nil
	}
	return json.Unmarshal(raw, out)
}

func jsonMarshalCompact(v any) (json.RawMessage, error) {
	raw, err := json.Marshal(v)
	return json.RawMessage(raw), err
}
