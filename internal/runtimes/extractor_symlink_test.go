package runtimes

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractTarGz_CreatesRelativeSymlinkInsideRoot(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "jdk8.tar.gz")
	destDir := filepath.Join(dir, "extracted")

	f, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	content := []byte("manual")
	if err := tw.WriteHeader(&tar.Header{Name: "jdk8u514-b01/ja_JP.UTF-8/man1/java.1", Mode: 0o644, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	// Temurin JDK 8 ships locale man symlinks like this; they previously
	// aborted the whole extraction.
	if err := tw.WriteHeader(&tar.Header{Name: "jdk8u514-b01/man/ja", Linkname: "../ja_JP.UTF-8", Typeflag: tar.TypeSymlink}); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if err := ExtractJDK(archivePath, destDir); err != nil {
		t.Fatalf("extract: %v", err)
	}
	link := filepath.Join(destDir, "man", "ja")
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("man/ja must be a symlink, mode %v", info.Mode())
	}
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.ToSlash(target) != "../ja_JP.UTF-8" {
		t.Fatalf("link target = %q", target)
	}
}

func TestExtractTarGz_EscapingSymlinkRejected(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "evil.tar.gz")
	destDir := filepath.Join(dir, "extracted")

	f, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "jdk-evil/man/ja", Linkname: "../../etc/passwd", Typeflag: tar.TypeSymlink}); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := ExtractJDK(archivePath, destDir); err == nil {
		t.Fatal("escaping symlink must be rejected")
	}
}
