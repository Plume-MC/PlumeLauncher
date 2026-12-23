package skins

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/internal/skinrender"
	"plumelauncher/internal/skins"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func testBitmap(t *testing.T) *ui.Bitmap {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	bmp, err := ui.DecodeBitmap(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return bmp
}

func TestPlacementsPort(t *testing.T) {
	fw, front := placements("classic", "front")
	if fw != 16 || len(front) != 6 {
		t.Fatalf("classic front: fw=%v parts=%d", fw, len(front))
	}
	// front order: rightArm first, sw=4
	if front[0].sw != 4 || front[0].sx != 44 {
		t.Fatalf("front first part = %+v", front[0])
	}
	fw, slim := placements("slim", "back")
	if fw != 14 {
		t.Fatalf("slim fw=%v", fw)
	}
	found := false
	for _, part := range slim {
		if part.sw == 3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("slim arms must sample 3 columns: %+v", slim)
	}
}

func TestSkinDialogRendersSeededAppearance(t *testing.T) {
	a := appmodel.NewApp()
	a.Skin.Set(appmodel.SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front",
		Preview:   testBitmap(t),
		SkinModel: skinrender.NewModel(solidSkinRGBA(), false),
		Appearance: &services.Appearance{
			Profile: &skins.Profile{
				ID: "u1", Name: "Steve",
				Skins: []skins.ProfileSkin{{ID: "s1", State: "ACTIVE", Variant: "CLASSIC", URL: "https://example/skin.png"}},
				Capes: []skins.ProfileCape{{ID: "c1", State: "ACTIVE", Alias: "Minecon"}},
			},
			LocalSkins: []services.ClosetSkin{{TextureKey: "k1", Variant: "classic"}},
		},
	})
	a.SkinOpen.Set(true)
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	for _, want := range []string{"Skin & Cape", "Classic (Steve) model", "Select File", "No Cape", "Minecon", "classic", "Preview", "Reset to default skin", "Front", "Back"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestOpenSkinCapeLoadErrorForOffline(t *testing.T) {
	a := appmodel.NewApp()
	a.Skins = services.NewSkinService(t.TempDir())
	a.Post = func(fn func()) { fn() }
	a.OpenSkinCape("offline-uuid", "mantap")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if a.Skin.Peek().LoadError != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if a.Skin.Peek().LoadError == "" {
		t.Fatalf("expected load error for offline account, state=%+v", a.Skin.Peek())
	}
	if a.Skin.Peek().Busy == "load" {
		t.Fatal("offline load error must clear the loading state")
	}
	if !a.SkinOpen.Peek() {
		t.Fatal("skin dialog must be open")
	}
}

func TestSkinDialogShowsLoadingSkeletons(t *testing.T) {
	a := appmodel.NewApp()
	a.Skin.Set(appmodel.SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front", Busy: "load",
	})
	a.SkinOpen.Set(true)
	tt := ui.NewTester(func() { Dialog(a) }, 1280, 900)
	tt.Frame()
	if !tt.HasText("Loading your skin...") {
		t.Errorf("missing skin loading label, texts %q", tt.Texts())
	}
	if tt.HasText("No capes yet") || tt.HasText("Skins you choose to keep") || tt.HasText("No custom skin yet") {
		t.Errorf("empty states must not show while loading, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
