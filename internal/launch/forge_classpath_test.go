package launch

import (
	"path/filepath"
	"strings"
	"testing"

	"plumelauncher/internal/metadata"
)

func TestBuildClasspathDedupesAndIncludesGeneratedLibraries(t *testing.T) {
	version := metadata.VersionDetail{
		ID:        "1.20.1-forge-47.3.0",
		Jar:       "1.20.1",
		MainClass: "cpw.mods.bootstraplauncher.BootstrapLauncher",
		Libraries: []metadata.Library{
			{Name: "a:b:1", Downloads: &metadata.LibraryDownloads{Artifact: metadata.DownloadInfo{URL: "https://maven.minecraftforge.net/a.jar", Path: "a/b/1/b-1.jar"}}},
			{Name: "a:b:1", Downloads: &metadata.LibraryDownloads{Artifact: metadata.DownloadInfo{URL: "https://maven.minecraftforge.net/a.jar", Path: "a/b/1/b-1.jar"}}},
			{Name: "net.minecraftforge:forge:1.20.1-47.3.0:client", Downloads: &metadata.LibraryDownloads{Artifact: metadata.DownloadInfo{Path: "net/minecraftforge/forge/1.20.1-47.3.0/forge-1.20.1-47.3.0-client.jar"}}},
		},
	}
	opts := Options{ClasspathRoot: "/data/plume"}
	cp := buildClasspath(version, opts)
	parts := strings.Split(cp, classpathSeparator())
	if len(parts) != 2 {
		t.Fatalf("classpath entries = %d (%v), want deduped lib + generated lib (no vanilla jar)", len(parts), parts)
	}
	if !strings.HasSuffix(filepath.ToSlash(parts[1]), "forge-1.20.1-47.3.0-client.jar") {
		t.Fatalf("generated library missing: %v", parts)
	}
}

func TestForgeStyleLaunchOmitsVanillaClientJar(t *testing.T) {
	version := metadata.VersionDetail{ID: "forge", Jar: "1.20.1", MainClass: "cpw.mods.bootstraplauncher.BootstrapLauncher",
		Libraries: []metadata.Library{{Name: "net.minecraftforge:forge:1.20.1-47.3.0:client", Downloads: &metadata.LibraryDownloads{Artifact: metadata.DownloadInfo{Path: "net/minecraftforge/forge/1.20.1-47.3.0/forge-1.20.1-47.3.0-client.jar"}}}},
	}
	cp := buildClasspath(version, Options{ClasspathRoot: "/data/plume"})
	if strings.Contains(cp, "versions/1.20.1/1.20.1.jar") {
		t.Fatalf("forge launch must not include the vanilla client jar: %q", cp)
	}
}

func TestReplaceVarsExposesForgeLibraryVariables(t *testing.T) {
	version := metadata.VersionDetail{ID: "forge", Jar: "1.20.1"}
	opts := Options{ClasspathRoot: "/data/plume"}
	got := replaceVars("${library_directory}|${classpath_separator}", version, opts)
	want := filepath.Join("/data/plume", "libraries") + "|" + classpathSeparator()
	if got != want {
		t.Fatalf("vars = %q, want %q", got, want)
	}
}
