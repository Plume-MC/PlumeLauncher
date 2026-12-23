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

func pngBytes(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPreviewLocalSkinStagesWithoutUpload(t *testing.T) {
	root := t.TempDir()
	svc := services.NewSkinService(root)
	key, err := svc.SaveLocalSkin(pngBytes(t, color.RGBA{R: 10, G: 120, B: 200, A: 255}), skins.VariantSlim)
	if err != nil {
		t.Fatal(err)
	}
	a := appmodel.NewApp()
	a.Skins = svc
	a.Skin.Set(appmodel.SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front",
		SkinModel: skinrender.NewModel(solidSkinRGBA(), false),
	})
	a.SkinOpen.Set(true)
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Dialog(a) }, 1280, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.PreviewLocalSkin(services.ClosetSkin{TextureKey: key, Variant: "slim"})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !a.Skin.Peek().Draft {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	st := a.Skin.Peek()
	if !st.Draft || st.DraftKey != key {
		t.Fatalf("preview must stage the saved skin: draft=%v key=%q", st.Draft, st.DraftKey)
	}
	if st.Busy != "" {
		t.Fatalf("preview must not start an upload write, busy=%q", st.Busy)
	}
	for _, want := range []string{"Just a preview", "Discard", "Apply changes"} {
		if !tt.HasText(want) {
			t.Errorf("staged UI missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDiscardSkinDraftRestoresProfile(t *testing.T) {
	a := appmodel.NewApp()
	a.Skin.Set(appmodel.SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front",
		Draft: true, DraftKey: "k1",
		SkinModel: skinrender.NewModel(solidSkinRGBA(), false),
	})
	a.SkinOpen.Set(true)
	a.DiscardSkinDraft()
	st := a.Skin.Peek()
	if st.Draft || st.DraftKey != "" {
		t.Fatalf("discard must clear draft: draft=%v key=%q", st.Draft, st.DraftKey)
	}
}

func TestCapeTilePreviewsAndShowsInPreview(t *testing.T) {
	a := appmodel.NewApp()
	skin := skinrender.NewModel(solidSkinRGBA(), false)
	a.Skin.Set(appmodel.SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "back",
		SkinModel: skin,
		Appearance: &services.Appearance{
			Profile: &skins.Profile{
				ID: "u1", Name: "Steve",
				Capes: []skins.ProfileCape{{ID: "c1", State: "ACTIVE", Alias: "Minecon"}},
			},
		},
		CapeImages: map[string]*ui.Bitmap{"c1": testBitmap(t)},
		CapePixels: map[string]*image.RGBA{"c1": solidCapeRGBA()},
	})
	a.PreviewCape("c1")
	if got := a.Skin.Peek().SkinModel; got == nil || got.Cape == nil {
		t.Fatal("staged cape must attach to the preview model")
	}
	a.SkinOpen.Set(true)
	tt := ui.NewTester(func() { Dialog(a) }, 1280, 900)
	tt.Frame()
	for _, want := range []string{"Capes", "No Cape", "Minecon", "Saved skins", "Apply changes"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func solidCapeRGBA() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 40, B: 220, A: 255})
		}
	}
	return img
}
