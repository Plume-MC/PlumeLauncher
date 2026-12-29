package assets

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func uiFontFamilies() []ui.FontFamily { return ui.FontFamilies() }

func TestIconSetCoversManifest(t *testing.T) {
	names := IconNames()
	if len(names) < 38 {
		t.Fatalf("icons = %d, want at least the 38 manifest icons", len(names))
	}
	for _, want := range []string{"player-play", "player-stop", "download", "settings", "trash", "search", "minus", "maximize", "minimize"} {
		if Icon(want) == nil {
			t.Errorf("icon %q missing", want)
		}
	}
	if Icon("definitely-not-an-icon") != nil {
		t.Errorf("unknown icon must be nil")
	}
}

func TestBrandAssetsDecode(t *testing.T) {
	if PlumeMark() == nil || Logo() == nil || Logo512() == nil {
		t.Fatal("brand bitmaps missing")
	}
	if w, h := PlumeMark().Size(); w != 256 || h != 256 {
		t.Errorf("mark size = %dx%d, want 256x256", w, h)
	}
	if MarkSVG() == nil {
		t.Fatal("mark svg missing")
	}
}

func TestRegisterFonts(t *testing.T) {
	RegisterFonts()
	foundSans, foundMono := false, false
	for _, f := range uiFontFamilies() {
		if f.Name == "Geist" {
			foundSans = true
		}
		if f.Name == "Geist Mono" {
			foundMono = true
		}
	}
	if !foundSans || !foundMono {
		t.Errorf("registered fonts not listed: sans=%v mono=%v", foundSans, foundMono)
	}
}

func TestLoaderIconsDecode(t *testing.T) {
	for _, name := range []string{"vanilla", "fabric", "quilt"} {
		if LoaderIcon(name) == nil {
			t.Errorf("loader %q missing", name)
		}
	}
}

func TestScenesDecodeAndStable(t *testing.T) {
	for _, id := range []string{"a", "inst-alpha", "a-very-long-instance-id", ""} {
		first := SceneForID(id)
		if SceneForID(id) != first {
			t.Errorf("scene for %q must be stable", id)
		}
		if w, h := first.Size(); w != 1280 || h != 720 {
			t.Errorf("scene for %q size %dx%d, want 1280x720", id, w, h)
		}
	}
	seen := map[*ui.Bitmap]bool{}
	for i := 0; i < 64; i++ {
		seen[SceneForID(fmt.Sprint(i))] = true
	}
	if len(seen) < 3 {
		t.Errorf("scene pool should spread, got %d distinct over 64 ids", len(seen))
	}
}
