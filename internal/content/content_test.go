package content

import (
	"testing"

	"plumelauncher/internal/instances"
)

func TestGameDirResolvesInstanceMinecraftDir(t *testing.T) {
	dataRoot, id, gameDir := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	got, err := mgr.GameDir(id)
	if err != nil {
		t.Fatalf("GameDir: %v", err)
	}
	if got != gameDir {
		t.Errorf("GameDir = %q, want %q", got, gameDir)
	}
}

func TestGameDirUnknownInstance(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))
	if _, err := mgr.GameDir("no-such-instance"); err == nil {
		t.Fatal("expected error for unknown instance")
	}
}

func TestValidateEntryNameRejectsTraversal(t *testing.T) {
	for _, bad := range []string{"", ".", "..", "../outside", "a/b", `a\b`, "mods/../../x"} {
		if err := validateEntryName(bad); err == nil {
			t.Errorf("validateEntryName(%q) = nil, want error", bad)
		}
	}
	for _, good := range []string{"example.jar", "example.jar.disabled", "My Pack.zip"} {
		if err := validateEntryName(good); err != nil {
			t.Errorf("validateEntryName(%q) = %v, want nil", good, err)
		}
	}
}

func TestKindDirNameMapping(t *testing.T) {
	cases := map[Kind]string{
		KindMod:          "mods",
		KindResourcePack: "resourcepacks",
		KindShaderPack:   "shaderpacks",
	}
	for kind, want := range cases {
		got, ok := kind.dirName()
		if !ok || got != want {
			t.Errorf("kind %q dirName = %q,%v want %q,true", kind, got, ok, want)
		}
	}
	if _, ok := KindDatapack.dirName(); ok {
		t.Error("datapack must not use a simple folder mapping")
	}
}
