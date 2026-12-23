package appmodel

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/internal/skinrender"
	"plumelauncher/internal/skins"
)

func testSkinPNG(t *testing.T, c color.RGBA) []byte {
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

func waitSkinIdle(t *testing.T, a *App) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && a.Skin.Peek().Busy != "" {
		time.Sleep(5 * time.Millisecond)
	}
	if b := a.Skin.Peek().Busy; b != "" {
		t.Fatalf("skin stayed busy: %q", b)
	}
}

func TestImportSkinFileStagesPreviewOnly(t *testing.T) {
	root := t.TempDir()
	svc := services.NewSkinService(root)
	a := NewApp()
	a.Skins = svc
	a.Post = func(fn func()) { fn() }
	a.Skin.Set(SkinState{Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front"})
	a.SkinOpen.Set(true)
	path := filepath.Join(t.TempDir(), "new.png")
	if err := os.WriteFile(path, testSkinPNG(t, color.RGBA{R: 12, G: 90, B: 200, A: 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	a.UploadSkinFile(path)
	waitSkinIdle(t, a)
	st := a.Skin.Peek()
	if !st.Draft {
		t.Fatalf("import must stage preview: draft=%v key=%q", st.Draft, st.DraftKey)
	}
	if st.DraftKey != "" {
		t.Fatalf("import must not save to the closet before Apply, key=%q", st.DraftKey)
	}
	if st.Error != "" {
		t.Fatalf("import must not attempt a profile write, err=%q", st.Error)
	}
	if st.Appearance != nil && len(st.Appearance.LocalSkins) != 0 {
		t.Fatalf("import must not save to closet before Apply, got %+v", st.Appearance.LocalSkins)
	}
	if st.SkinModel == nil || st.Preview == nil {
		t.Fatal("import must build the preview model")
	}
}

func TestBackupSkinAndApplyBackupBeforeWrite(t *testing.T) {
	svc := services.NewSkinService(t.TempDir())
	a := NewApp()
	a.Skins = svc
	a.Post = func(fn func()) { fn() }
	activePNG := testSkinPNG(t, color.RGBA{R: 180, G: 40, B: 40, A: 255})
	a.Skin.Set(SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front",
		SkinModel: skinrender.NewModel(&image.RGBA{}, false),
		ActivePNG: activePNG,
		Appearance: &services.Appearance{
			Profile: &skins.Profile{
				ID: "u1", Name: "Steve",
				Skins: []skins.ProfileSkin{{ID: "s1", State: "ACTIVE", Variant: "CLASSIC"}},
			},
		},
	})
	a.SkinOpen.Set(true)
	a.BackupSkin()
	st := a.Skin.Peek()
	if st.BackupKey == "" || len(st.Appearance.LocalSkins) != 1 {
		t.Fatalf("manual backup missing: key=%q local=%d", st.BackupKey, len(st.Appearance.LocalSkins))
	}
	if st.Toast != "Current skin backed up." {
		t.Fatalf("backup toast = %q", st.Toast)
	}

	// Applying a staged skin must save the active skin first, even if the
	// Mojang write then fails (no Microsoft account in this unit test).
	newKey, err := svc.SaveLocalSkin(testSkinPNG(t, color.RGBA{R: 20, G: 160, B: 80, A: 255}), skins.VariantClassic)
	if err != nil {
		t.Fatal(err)
	}
	a.Skin.Update(func(s SkinState) SkinState {
		s.Draft = true
		s.DraftKey = newKey
		s.BackupKey = ""
		return s
	})
	a.ApplyDraftSkin()
	waitSkinIdle(t, a)
	st = a.Skin.Peek()
	if st.BackupKey == "" {
		t.Fatal("apply must back up the active skin before writing")
	}
	if st.Appearance == nil || len(st.Appearance.LocalSkins) < 2 {
		t.Fatalf("backup and staged skin must both be in the closet, got %+v", st.Appearance)
	}
}
