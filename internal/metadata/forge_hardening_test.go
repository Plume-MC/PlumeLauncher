package metadata

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRunClientProcessorsRejectsTamperedInstaller(t *testing.T) {
	dir := t.TempDir()
	client := NewClient(dir)
	installerPath := client.InstallerCachePath("forge", "1.20.1", "47.3.0")
	if err := os.MkdirAll(filepath.Dir(installerPath), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("install_profile.json")
	_, _ = w.Write([]byte(`{"spec":1,"processors":[{"sides":["client"],"jar":"a:b:1","args":[]}]}`))
	w, _ = zw.Create("version.json")
	_, _ = w.Write([]byte(`{"id":"forge"}`))
	_ = zw.Close()
	if err := os.WriteFile(installerPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// No checksum sidecar: runner must refuse before executing anything.
	if err := client.RunClientProcessors(context.Background(), "forge", "1.20.1", "47.3.0", "/usr/bin/java"); err == nil {
		t.Fatal("missing installer checksum must be rejected")
	}
	// Wrong checksum sidecar: same refusal.
	if err := os.WriteFile(installerPath+".sha1", []byte("0000000000000000000000000000000000000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := client.RunClientProcessors(context.Background(), "forge", "1.20.1", "47.3.0", "/usr/bin/java"); err == nil {
		t.Fatal("mismatched installer checksum must be rejected")
	}
}

func TestExtractInstallerResourcesRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	installer := filepath.Join(dir, "bad-installer.jar")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("maven/../../evil.jar")
	_, _ = w.Write([]byte("evil"))
	_ = zw.Close()
	if err := os.WriteFile(installer, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	libRoot := filepath.Join(dir, "libraries")
	extractDir := filepath.Join(dir, "extract")
	if err := extractInstallerResources(installer, libRoot, extractDir); err == nil {
		t.Fatal("traversal installer entry must be rejected")
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.jar")); !os.IsNotExist(err) {
		t.Fatal("traversal entry wrote outside staging")
	}
}
