package content

import (
	"path/filepath"
	"testing"
)

func TestListWorldsReportsLevelDatAndSize(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	writeFileFixture(t, filepath.Join(gameDir, "saves", "NoLevel", "readme.txt"), "hello")

	worlds, err := mgr.ListWorlds(id)
	if err != nil {
		t.Fatalf("ListWorlds: %v", err)
	}
	byName := map[string]World{}
	for _, w := range worlds {
		byName[w.Name] = w
	}
	mw, ok := byName["MyWorld"]
	if !ok {
		t.Fatalf("MyWorld missing: %+v", worlds)
	}
	if !mw.HasLevelDat {
		t.Errorf("MyWorld should have level.dat: %+v", mw)
	}
	if mw.SizeBytes <= int64(len("leveldata")) {
		t.Errorf("MyWorld size = %d, want > %d (datapack counted)", mw.SizeBytes, len("leveldata"))
	}
	nl, ok := byName["NoLevel"]
	if !ok || nl.HasLevelDat {
		t.Errorf("NoLevel = %+v ok=%v, want present without level.dat", nl, ok)
	}
}
