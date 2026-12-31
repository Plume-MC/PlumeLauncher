package metadata

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateProcessorArgRejectsInjection(t *testing.T) {
	roots := []string{"/data/plume", "/tmp/extract"}
	good := []string{"--task", "MCP_DATA", "/data/plume/libraries/a.jar", "/tmp/extract/data/x"}
	for _, arg := range good {
		if err := validateProcessorArg(arg, roots); err != nil {
			t.Errorf("validateProcessorArg(%q) = %v", arg, err)
		}
	}
	bad := []string{"@args.txt", "/etc/passwd", "../escape", "C:\\evil", "line\nbreak", "nul\x00byte"}
	for _, arg := range bad {
		if err := validateProcessorArg(arg, roots); err == nil {
			t.Errorf("validateProcessorArg(%q) accepted unsafe arg", arg)
		}
	}
}

func TestVerifyCachedInstallerRequiresMatchingChecksum(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "forge-installer.jar")
	if err := os.WriteFile(path, []byte("installer-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyCachedInstaller(path); err == nil {
		t.Fatal("missing checksum must fail")
	}
	sum := installerSHA1(t, []byte("installer-bytes"))
	if err := os.WriteFile(path+".sha1", []byte(sum+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyCachedInstaller(path); err != nil {
		t.Fatalf("valid checksum rejected: %v", err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyCachedInstaller(path); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("tampered installer err = %v", err)
	}
}

func TestProcessorOutputSpecInfersUnflaggedOutputs(t *testing.T) {
	dir := t.TempDir()
	srg := filepath.Join(dir, "client-srg.jar")
	slim := filepath.Join(dir, "client-slim.jar")
	extra := filepath.Join(dir, "client-extra.jar")
	patched := filepath.Join(dir, "forge-client.jar")
	sum := strings.Repeat("a", 40)
	vars := map[string]string{
		"MC_SRG": srg, "MC_SLIM": slim, "MC_EXTRA": extra,
		"MC_SLIM_SHA": sum, "PATCHED": patched, "PATCHED_SHA": sum,
	}
	spec := processorOutputSpec(ForgeProcessor{Args: []string{
		"--output", "{PATCHED}", "--slim", "{MC_SLIM}", "--extra", "{MC_EXTRA}",
	}}, vars, dir, dir)
	if len(spec) != 3 {
		t.Fatalf("spec = %+v, want 3 inferred outputs", spec)
	}
	if spec[patched] != sum || spec[slim] != sum || spec[extra] != "" {
		t.Fatalf("spec hashes = %+v", spec)
	}
	declared := map[string]string{srg: sum}
	got := processorOutputSpec(ForgeProcessor{Outputs: declared, Args: []string{"--output", "{PATCHED}"}}, vars, dir, dir)
	if len(got) != 1 || got[srg] != sum {
		t.Fatalf("declared outputs must win, got %+v", got)
	}
}
