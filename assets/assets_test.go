package assets

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func uiFontFamilies() []ui.FontFamily { return ui.FontFamilies() }

func TestIconSetCoversManifest(t *testing.T) {
	names := IconNames()
	if len(names) < 38 {
		t.Fatalf("icons = %d, want at least the 38 manifest icons", len(names))
	}
	for _, want := range []string{"player-play", "player-stop", "download", "settings", "trash", "search"} {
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
