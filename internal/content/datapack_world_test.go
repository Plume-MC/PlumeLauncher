package content

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallDatapackIntoDifferentWorlds(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	installStub(t, mgr)

	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "datapack", VersionID: "v1", World: "World A"}, nil); err != nil {
		t.Fatalf("install into World A: %v", err)
	}
	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "datapack", VersionID: "v1", World: "World B"}, nil); err != nil {
		t.Fatalf("install into World B: %v", err)
	}
	for _, world := range []string{"World A", "World B"} {
		if _, err := os.Stat(filepath.Join(gameDir, "saves", world, "datapacks", "a.jar")); err != nil {
			t.Errorf("%s missing datapack: %v", world, err)
		}
		rec, ok := mgr.FindInstalledByProjectInWorld(id, "proj-x", world)
		if !ok || rec.VersionID != "v1" {
			t.Errorf("%s installed record = %+v ok=%v", world, rec, ok)
		}
	}
	if _, ok := mgr.FindInstalledByProjectInWorld(id, "proj-x", "World C"); ok {
		t.Error("World C must not report installed")
	}
}
