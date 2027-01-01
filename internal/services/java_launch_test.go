package services

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/metadata"
)

func writeFakeManagedJDK(t *testing.T, dataRoot string, major int, version string) {
	t.Helper()
	binDir := filepath.Join(dataRoot, "runtimes", "java", "21", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Only the file presence matters: ListManaged looks for java.exe on
	// Windows and java elsewhere, while validation is stubbed below so the
	// file never needs to be executable on any OS.
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	if err := os.WriteFile(filepath.Join(binDir, name), []byte("fake-jdk-stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"major":` + strconv.Itoa(major) + `,"version":"` + version + `"}`
	if err := os.WriteFile(filepath.Join(dataRoot, "runtimes", "java", "21", "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchJavaCandidatesIncludesManaged(t *testing.T) {
	dir := t.TempDir()
	writeFakeManagedJDK(t, dir, 21, "21.0.2")

	origScan := scanJavaInstallations
	origValidate := validateJavaPath
	t.Cleanup(func() {
		scanJavaInstallations = origScan
		validateJavaPath = origValidate
	})
	scanJavaInstallations = func() ([]java.JavaInfo, error) {
		return nil, nil
	}
	validateJavaPath = func(path string, requiredMajor int) (*java.JavaInfo, error) {
		if strings.HasPrefix(path, dir) {
			return &java.JavaInfo{Path: path, Version: "21.0.2", Major: 21}, nil
		}
		return nil, os.ErrNotExist
	}

	candidates, err := launchJavaCandidates(dir, instances.DefaultLauncherDefaults())
	if err != nil {
		t.Fatalf("launchJavaCandidates: %v", err)
	}
	wantDir := dir
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		wantDir = resolved
	}
	for _, c := range candidates {
		if c.Major == 21 && (strings.HasPrefix(c.Path, dir) || strings.HasPrefix(c.Path, wantDir)) {
			return
		}
	}
	t.Fatalf("managed JDK missing from candidates: %+v", candidates)
}

func TestLoaderVersionFromDetailID(t *testing.T) {
	fabric := &instances.Instance{Loader: instances.LoaderFabric, MCVersion: "1.20.4", LoaderVersion: "0.15.11"}
	if got := loaderVersionFromDetailID("fabric-loader-0.20.1-1.20.4", fabric); got != "0.20.1" {
		t.Fatalf("fabric detail ID = %q, want 0.20.1", got)
	}
	if got := loaderVersionFromDetailID("fabric-loader-0.16.14-1.20.1", &instances.Instance{Loader: instances.LoaderFabric, MCVersion: "1.20.1"}); got != "0.16.14" {
		t.Fatalf("fabric detail ID = %q, want 0.16.14", got)
	}
	quilt := &instances.Instance{Loader: instances.LoaderQuilt, MCVersion: "1.20.4"}
	if got := loaderVersionFromDetailID("quilt-loader-0.27.0-beta.1-1.20.4", quilt); got != "0.27.0-beta.1" {
		t.Fatalf("quilt detail ID = %q, want 0.27.0-beta.1", got)
	}
	vanilla := &instances.Instance{Loader: instances.LoaderVanilla, MCVersion: "1.20.4"}
	if got := loaderVersionFromDetailID("1.20.4", vanilla); got != "" {
		t.Fatalf("vanilla detail ID = %q, want empty", got)
	}
}

func TestPersistEffectiveLoaderVersion(t *testing.T) {
	dir := t.TempDir()
	manager := instances.NewManager(dir, instances.DefaultLauncherDefaults())
	inst, err := manager.CreateWithLoaderVersion("Pack", "1.20.4", instances.LoaderFabric, "0.15.11")
	if err != nil {
		t.Fatal(err)
	}
	svc := &HomeService{Instances: manager}
	svc.persistEffectiveLoaderVersion(inst, "0.15.11")
	got, err := manager.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LoaderVersion != "0.15.11" {
		t.Fatalf("same-version persist changed loader to %q", got.LoaderVersion)
	}
	svc.persistEffectiveLoaderVersion(inst, "0.20.1")
	got, err = manager.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LoaderVersion != "0.20.1" {
		t.Fatalf("persisted loader = %q, want 0.20.1", got.LoaderVersion)
	}
}

func TestLaunchRequiredMajorPrefersDetailJavaVersion(t *testing.T) {
	loader := metadata.VersionDetail{ID: "fabric-loader-0.16.14-1.20.1"}
	if got := launchRequiredMajor(loader, "1.20.1"); got != 17 {
		t.Fatalf("loader detail required = %d, want 17", got)
	}
	withField := metadata.VersionDetail{
		ID:          "26.2",
		JavaVersion: metadata.JavaVersion{Component: "jre-legacy", MajorVersion: 25},
	}
	if got := launchRequiredMajor(withField, "26.2"); got != 25 {
		t.Fatalf("detail javaVersion required = %d, want 25", got)
	}
	if got := launchRequiredMajor(metadata.VersionDetail{ID: "1.16.5"}, "1.16.5"); got != 8 {
		t.Fatalf("plain detail required = %d, want 8", got)
	}
}

func TestLoaderVersionFromDetailIDForForgeAndNeoForge(t *testing.T) {
	forge := &instances.Instance{Loader: instances.LoaderForge, MCVersion: "1.20.1"}
	if got := loaderVersionFromDetailID("1.20.1-forge-47.4.32", forge); got != "47.4.32" {
		t.Errorf("forge = %q, want 47.4.32", got)
	}
	neoLegacy := &instances.Instance{Loader: instances.LoaderNeoForge, MCVersion: "1.20.1"}
	if got := loaderVersionFromDetailID("1.20.1-forge-47.1.106", neoLegacy); got != "1.20.1-47.1.106" {
		t.Errorf("neoforge legacy = %q, want 1.20.1-47.1.106", got)
	}
	neo := &instances.Instance{Loader: instances.LoaderNeoForge, MCVersion: "1.21.1"}
	if got := loaderVersionFromDetailID("neoforge-21.1.269", neo); got != "21.1.269" {
		t.Errorf("neoforge = %q, want 21.1.269", got)
	}
}

func TestLoaderJavaUnsupportedIsIncompatible(t *testing.T) {
	err := loaderJavaUnsupportedError(instances.LoaderNeoForge, 25)
	svcErr, ok := err.(*ServiceError)
	if !ok || svcErr.Code != ErrCodeIncompatible {
		t.Fatalf("error = %#v, want INCOMPATIBLE ServiceError", err)
	}
	if !strings.Contains(svcErr.Message, "neoforge") || !strings.Contains(svcErr.Message, "Java 25") {
		t.Fatalf("message = %q, want loader and Java major", svcErr.Message)
	}
}
