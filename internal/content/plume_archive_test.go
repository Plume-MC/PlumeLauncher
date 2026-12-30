package content

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var validPlumeManifest = `{
  "schemaVersion": 1,
  "kind": "plume-instance",
  "createdByVersion": "1.4.0",
  "instance": {"name":"Demo Instance","gameVersion":"1.21.4","loader":"fabric","loaderVersion":"0.20.1"},
  "settings": {"minRamMb":2048,"maxRamMb":4096,"windowMode":"windowed"},
  "files": [
    {"path":"mods/a.jar","sha256":"` + strings.Repeat("a", 64) + `","size":10,"role":"mod"},
    {"path":"config/x.toml","sha256":"` + strings.Repeat("b", 64) + `","size":5,"role":"config"}
  ],
  "options": {"includeWorlds": false}
}`

func TestParsePlumeManifestValid(t *testing.T) {
	m, err := ParsePlumeManifest(strings.NewReader(validPlumeManifest))
	if err != nil {
		t.Fatalf("ParsePlumeManifest: %v", err)
	}
	if m.Instance.Name != "Demo Instance" || len(m.Files) != 2 || m.Settings.MaxRamMB == nil || *m.Settings.MaxRamMB != 4096 {
		t.Fatalf("manifest = %+v", m)
	}
}

func TestParsePlumeManifestRejectsInvalid(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(validPlumeManifest, old, new, 1) }
	cases := map[string]string{
		"bad schema":      replace(`"schemaVersion": 1`, `"schemaVersion": 2`),
		"bad kind":        replace(`"plume-instance"`, `"other"`),
		"empty name":      replace(`"Demo Instance"`, `""`),
		"bad loader":      replace(`"fabric"`, `"liteloader"`),
		"traversal":       replace(`"mods/a.jar"`, `"../a.jar"`),
		"bad role":        replace(`"role":"mod"`, `"role":"script"`),
		"role path":       replace(`"mods/a.jar"`, `"config/a.jar"`),
		"bad sha":         replace(strings.Repeat("a", 64), "zz"),
		"negative size":   replace(`"size":10`, `"size":-1`),
		"unknown field":   replace(`"includeWorlds": false`, `"includeWorlds": false, "extra": true`),
		"bad window mode": replace(`"windowed"`, `"floating"`),
	}
	for name, body := range cases {
		if _, err := ParsePlumeManifest(strings.NewReader(body)); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
	dup := strings.Replace(validPlumeManifest, `{"path":"config/x.toml","sha256":"`+strings.Repeat("b", 64)+`","size":5,"role":"config"}`, `{"path":"mods/a.jar","sha256":"`+strings.Repeat("b", 64)+`","size":5,"role":"mod"}`, 1)
	if _, err := ParsePlumeManifest(strings.NewReader(dup)); !errors.Is(err, ErrValidation) {
		t.Errorf("duplicate path err = %v, want ErrValidation", err)
	}
}

func TestReadPlumeManifestFromZip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "pack.plume.zip")
	writeZipFixture(t, zipPath, map[string]string{
		"manifest.json":      validPlumeManifest,
		"payload/mods/a.jar": "0123456789",
	})
	m, err := ReadPlumeManifest(zipPath)
	if err != nil {
		t.Fatalf("ReadPlumeManifest: %v", err)
	}
	if m.Instance.GameVersion != "1.21.4" {
		t.Fatalf("manifest = %+v", m)
	}

	missing := filepath.Join(dir, "missing.zip")
	writeZipFixture(t, missing, map[string]string{"other.txt": "x"})
	if _, err := ReadPlumeManifest(missing); !errors.Is(err, ErrValidation) {
		t.Fatalf("missing manifest err = %v", err)
	}
	if _, err := os.Stat(zipPath); err != nil {
		t.Fatal(err)
	}
}
