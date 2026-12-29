package content

import (
	"path/filepath"
	"testing"
)

func TestListScreenshotsReadsDimensions(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	writeFileFixture(t, filepath.Join(gameDir, "screenshots", "notes.txt"), "ignore me")
	writeFileFixture(t, filepath.Join(gameDir, "screenshots", "bad.png"), "not a png")

	shots, err := mgr.ListScreenshots(id)
	if err != nil {
		t.Fatalf("ListScreenshots: %v", err)
	}
	byName := map[string]Screenshot{}
	for _, s := range shots {
		byName[s.Name] = s
	}
	shot, ok := byName["shot.png"]
	if !ok {
		t.Fatalf("shot.png missing: %+v", shots)
	}
	if shot.Width != 2 || shot.Height != 3 {
		t.Errorf("shot.png dims = %dx%d, want 2x3", shot.Width, shot.Height)
	}
	if _, ok := byName["notes.txt"]; ok {
		t.Error("notes.txt must not be listed as a screenshot")
	}
	if bad, ok := byName["bad.png"]; !ok || bad.Width != 0 {
		t.Errorf("bad.png = %+v ok=%v, want listed with zero dims", bad, ok)
	}
}
