package content

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plumelauncher/internal/instances"
)

const validIndexJSON = `{
  "formatVersion": 1,
  "game": "minecraft",
  "versionId": "1.0.0",
  "name": "Demo Pack",
  "dependencies": {"minecraft": "1.21.4", "fabric-loader": "0.16.9", "java": "21"},
  "files": [
    {"path": "mods/a.jar", "hashes": {"sha1": "aaa", "sha512": "bbb"}, "downloads": ["https://cdn.example/a.jar"], "fileSize": 3, "env": {"client": "required", "server": "optional"}},
    {"path": "mods/server-only.jar", "hashes": {"sha1": "ccc"}, "downloads": ["https://cdn.example/s.jar"], "env": {"client": "unsupported", "server": "required"}},
    {"path": "config/x.toml", "hashes": {"sha512": "ddd"}, "downloads": ["https://cdn.example/x.toml"]}
  ]
}`

func TestParseModpackIndexValid(t *testing.T) {
	idx, err := ParseModpackIndex(strings.NewReader(validIndexJSON))
	if err != nil {
		t.Fatalf("ParseModpackIndex: %v", err)
	}
	if idx.MinecraftVersion() != "1.21.4" {
		t.Errorf("mc = %q", idx.MinecraftVersion())
	}
	loaderType, loaderVersion, key, supported := idx.Loader()
	if loaderType != instances.LoaderFabric || loaderVersion != "0.16.9" || key != "fabric-loader" || !supported {
		t.Errorf("loader = %v %q %q supported=%v", loaderType, loaderVersion, key, supported)
	}
	if !idx.Files[0].ClientIncluded() {
		t.Error("required client file must be included")
	}
	if idx.Files[1].ClientIncluded() {
		t.Error("server-only file must be excluded on client")
	}
	if !idx.Files[2].ClientIncluded() {
		t.Error("file without env must be included")
	}
}

func TestParseModpackIndexRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"bad format":   `{"formatVersion":2,"dependencies":{"minecraft":"1.21.4"},"files":[]}`,
		"no minecraft": `{"formatVersion":1,"dependencies":{},"files":[]}`,
		"traversal":    `{"formatVersion":1,"dependencies":{"minecraft":"1.21.4"},"files":[{"path":"../evil.jar","hashes":{"sha1":"x"},"downloads":["https://x/y"]}]}`,
		"no download":  `{"formatVersion":1,"dependencies":{"minecraft":"1.21.4"},"files":[{"path":"mods/a.jar","hashes":{"sha1":"x"}}]}`,
		"no hashes":    `{"formatVersion":1,"dependencies":{"minecraft":"1.21.4"},"files":[{"path":"mods/a.jar","downloads":["https://x/y"]}]}`,
	}
	for name, body := range cases {
		if _, err := ParseModpackIndex(strings.NewReader(body)); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
}

func TestModpackLoaderAcceptsForge(t *testing.T) {
	idx, err := ParseModpackIndex(strings.NewReader(`{"formatVersion":1,"dependencies":{"minecraft":"1.21.4","forge":"52.0.1"},"files":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	loaderType, version, key, supported := idx.Loader()
	if !supported || key != "forge" || loaderType != "forge" || version != "52.0.1" {
		t.Errorf("forge pack loader = %q %q key=%q supported=%v", loaderType, version, key, supported)
	}
}

func TestReadModpackIndexFromZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("modrinth.index.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(validIndexJSON)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "pack.mrpack")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	idx, err := ReadModpackIndex(path)
	if err != nil {
		t.Fatalf("ReadModpackIndex: %v", err)
	}
	if idx.Name != "Demo Pack" || len(idx.Files) != 3 {
		t.Errorf("idx = %+v", idx)
	}
}
