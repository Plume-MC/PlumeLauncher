package metadata

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestInstallerSupportsJavaByBundledASM(t *testing.T) {
	withASM := func(asm string) *VersionDetail {
		return &VersionDetail{Libraries: []Library{{Name: "org.ow2.asm:asm:" + asm}}}
	}
	if installerSupportsJava(withASM("9.5"), 25) {
		t.Error("ASM 9.5 must not support Java 25")
	}
	if !installerSupportsJava(withASM("9.10.1"), 25) {
		t.Error("ASM 9.10.1 must support Java 25")
	}
	if !installerSupportsJava(&VersionDetail{}, 25) {
		t.Error("installer without ASM metadata must be treated permissively")
	}
	if !installerSupportsJava(withASM("9.5"), 0) {
		t.Error("unknown Java major must be permissive")
	}
	if got := installerASMVersion(withASM("9.10.1@jar")); got != "9.10.1" {
		t.Errorf("installerASMVersion classifier form = %q, want 9.10.1", got)
	}
}

type stubRoundTripper func(*http.Request) (*http.Response, error)

func (f stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestUpgradeInstallerASMRewritesRuntimeLibrariesAndArgs(t *testing.T) {
	const sha1 = "56aa2b39b149ce19c6ea86324198e4829e09a4c6"
	client := NewClient(t.TempDir())
	client.httpClient = &http.Client{Transport: stubRoundTripper(func(req *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(req.URL.Path, ".sha1") {
			t.Errorf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(sha1 + "\n"))}, nil
	})}
	detail := &VersionDetail{
		Libraries: []Library{
			{Name: "org.ow2.asm:asm:9.5", Downloads: &LibraryDownloads{Artifact: DownloadInfo{SHA1: "old"}}},
			{Name: "org.ow2.asm:asm-commons:9.5"},
			{Name: "net.minecraft:client:1.20.1"},
		},
		ProcessorLibraries: []Library{{Name: "org.ow2.asm:asm:9.3"}},
		Arguments: &Arguments{JVM: []Argument{
			{StringValue: "-p"},
			{StringValue: "${library_directory}/org/ow2/asm/asm/9.5/asm-9.5.jar${classpath_separator}${library_directory}/org/ow2/asm/asm-commons/9.5/asm-commons-9.5.jar"},
		}},
	}
	upgraded, err := client.upgradeInstallerASM(t.Context(), detail, 25)
	if err != nil {
		t.Fatalf("upgradeInstallerASM: %v", err)
	}
	if upgraded.Libraries[0].Name != "org.ow2.asm:asm:9.10.1" || upgraded.Libraries[1].Name != "org.ow2.asm:asm-commons:9.10.1" {
		t.Fatalf("runtime ASM not upgraded: %+v", upgraded.Libraries)
	}
	art := upgraded.Libraries[0].Downloads.Artifact
	wantURL := asmUpgradeBaseURL + ResolveMavenPath("org.ow2.asm:asm:9.10.1")
	if art.URL != wantURL || art.Path != ResolveMavenPath("org.ow2.asm:asm:9.10.1") || art.SHA1 != sha1 {
		t.Fatalf("artifact = %+v, want url %s", art, wantURL)
	}
	if upgraded.Libraries[2].Name != "net.minecraft:client:1.20.1" {
		t.Fatal("non-ASM library must be unchanged")
	}
	if upgraded.ProcessorLibraries[0].Name != "org.ow2.asm:asm:9.3" {
		t.Fatalf("processor ASM must keep installer-profile version: %q", upgraded.ProcessorLibraries[0].Name)
	}
	gotArg := upgraded.Arguments.JVM[1].StringValue
	if strings.Contains(gotArg, "asm-9.5.jar") || strings.Contains(gotArg, "asm-commons-9.5.jar") {
		t.Fatalf("old ASM paths remain in args: %s", gotArg)
	}
	if !strings.Contains(gotArg, "asm-9.10.1.jar") || !strings.Contains(gotArg, "asm-commons-9.10.1.jar") {
		t.Fatalf("new ASM paths missing in args: %s", gotArg)
	}
	if !installerSupportsJava(upgraded, 25) {
		t.Fatal("upgraded profile must support Java 25")
	}
}

func TestUpgradeInstallerASMWithoutASMLibrariesFails(t *testing.T) {
	client := NewClient(t.TempDir())
	if _, err := client.upgradeInstallerASM(t.Context(), &VersionDetail{}, 25); err == nil {
		t.Fatal("expected error when installer has no ASM libraries")
	}
}

func TestNormalizeNeoForgeLoaderVersion(t *testing.T) {
	if got := normalizeNeoForgeLoaderVersion("1.20.1", "47.1.106"); got != "1.20.1-47.1.106" {
		t.Errorf("legacy = %q, want 1.20.1-47.1.106", got)
	}
	if got := normalizeNeoForgeLoaderVersion("1.20.1", "1.20.1-47.1.106"); got != "1.20.1-47.1.106" {
		t.Errorf("prefixed = %q", got)
	}
	if got := normalizeNeoForgeLoaderVersion("1.21.1", "21.1.269"); got != "21.1.269" {
		t.Errorf("modern = %q", got)
	}
}
