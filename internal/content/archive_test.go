package content

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateArchivePath(t *testing.T) {
	bad := []string{"", "../x", "a/../b", "/abs", "a\\b", "a/./b", "a\x00b"}
	for _, p := range bad {
		if err := validateArchivePath(p); err == nil {
			t.Errorf("validateArchivePath(%q) = nil, want error", p)
		}
	}
	for _, p := range []string{"mods/a.jar", "config/x.toml", "saves/My World/level.dat"} {
		if err := validateArchivePath(p); err != nil {
			t.Errorf("validateArchivePath(%q) = %v", p, err)
		}
	}
}

func writeRawZip(t *testing.T, path string, entries []zipEntrySpec) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.symlink {
			h.SetMode(os.ModeSymlink | 0o777)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

type zipEntrySpec struct {
	name    string
	body    string
	symlink bool
}

func TestOpenSafeZipRejectsUnsafeEntries(t *testing.T) {
	cases := map[string][]zipEntrySpec{
		"traversal": {{name: "../evil.txt", body: "x"}},
		"duplicate": {{name: "mods/a.jar", body: "a"}, {name: "mods/a.jar", body: "b"}},
		"symlink":   {{name: "mods/link", body: "target", symlink: true}},
	}
	for name, entries := range cases {
		path := filepath.Join(t.TempDir(), name+".zip")
		writeRawZip(t, path, entries)
		zr, err := openSafeZip(path)
		if err == nil {
			zr.Close()
			t.Errorf("%s: openSafeZip accepted unsafe archive", name)
		}
		if !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
}

func TestExtractZipFilesKeepsSelectionAndContext(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.zip")
	writeRawZip(t, src, []zipEntrySpec{
		{name: "manifest.json", body: "{}"},
		{name: "payload/mods/a.jar", body: "abc"},
	})
	zr, err := openSafeZip(src)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := filepath.Join(dir, "out")
	extracted, err := extractZipFiles(context.Background(), zr, out, func(name string) string {
		return strings.TrimPrefix(name, "payload/")
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(extracted) != 2 {
		t.Fatalf("extracted = %#v", extracted)
	}
	data, err := os.ReadFile(filepath.Join(out, "mods", "a.jar"))
	if err != nil || string(data) != "abc" {
		t.Fatalf("file = %q, %v", data, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	zr2, err := openSafeZip(src)
	if err != nil {
		t.Fatal(err)
	}
	defer zr2.Close()
	if _, err := extractZipFiles(ctx, zr2, filepath.Join(dir, "out2"), func(name string) string {
		return strings.TrimPrefix(name, "payload/")
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled extract err = %v", err)
	}
}

func TestWriteZipAtomicLeavesNoPartialOnFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out.zip")
	err := writeZipAtomic(context.Background(), dest, func(_ context.Context, zw *zip.Writer) error {
		w, err := zw.Create("a.txt")
		if err != nil {
			return err
		}
		_, _ = w.Write([]byte("partial"))
		return ErrValidation
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("dest exists after failed export: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestStagingDirIsUniqueAndUnderDataRoot(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	a, err := mgr.stagingDir("import")
	if err != nil {
		t.Fatal(err)
	}
	b, err := mgr.stagingDir("import")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("staging dirs must be unique")
	}
	rel, err := filepath.Rel(mgr.DataRoot, a)
	if err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("staging dir %q escapes data root %q", a, mgr.DataRoot)
	}
}
