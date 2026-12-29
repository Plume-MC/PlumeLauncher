package content

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveScreenshotAndOpenMissing(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	if err := mgr.OpenScreenshot(id, "missing.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("OpenScreenshot missing err = %v, want ErrNotFound", err)
	}
	if err := mgr.RemoveScreenshot(id, "../level.dat"); !errors.Is(err, ErrValidation) {
		t.Fatalf("traversal remove err = %v, want ErrValidation", err)
	}
	if err := mgr.RemoveScreenshot(id, "shot.png"); err != nil {
		t.Fatalf("RemoveScreenshot: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "screenshots", "shot.png")); !os.IsNotExist(err) {
		t.Fatalf("shot.png should be removed, stat err = %v", err)
	}
}
