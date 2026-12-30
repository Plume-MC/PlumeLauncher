package appmodel

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func writeScreenshotPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScreenshotPreviewNavigateCopyAndDelete(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.CreateWithLoaderVersion("Shots", "1.21.4", instances.LoaderFabric, "0.20.1")
	if err != nil {
		t.Fatal(err)
	}
	instDir, _ := mgr.Dir(inst.ID)
	gameDir := filepath.Join(instDir, ".minecraft")
	writeScreenshotPNG(t, filepath.Join(gameDir, "screenshots", "a.png"))
	writeScreenshotPNG(t, filepath.Join(gameDir, "screenshots", "b.png"))

	svc := services.NewContentService(dataRoot, mgr)
	app := NewApp()
	app.ContentSvc = svc
	app.LoadContent(inst.ID)
	waitFor(t, func() bool { return !app.Content.Peek().Loading && len(app.Content.Peek().Screenshots) == 2 })
	app.SetContentTab(ContentTabScreenshots)

	first := app.Content.Peek().Screenshots[0].Name
	second := app.Content.Peek().Screenshots[1].Name
	app.OpenScreenshotPreview(first)
	waitFor(t, func() bool {
		st := app.Content.Peek()
		return st.ScreenshotPreview == first && !st.ScreenshotPreviewLoading && st.ScreenshotPreviewImage != nil
	})
	app.StepScreenshotPreview(1)
	waitFor(t, func() bool {
		st := app.Content.Peek()
		return st.ScreenshotPreview == second && !st.ScreenshotPreviewLoading && st.ScreenshotPreviewImage != nil
	})
	app.StepScreenshotPreview(1)
	waitFor(t, func() bool { return app.Content.Peek().ScreenshotPreview == first })

	var copied []byte
	app.WriteClipboardImage = func(data []byte) error {
		copied = append([]byte(nil), data...)
		return nil
	}
	app.CopyScreenshotToClipboard()
	waitFor(t, func() bool { return app.Content.Peek().ScreenshotPreviewNotice != "" })
	if len(copied) < 8 || copied[0] != 0x89 || copied[1] != 'P' {
		t.Fatalf("clipboard image = %d bytes, want PNG", len(copied))
	}

	app.RequestRemovePreviewScreenshot()
	app.ConfirmContentAction()
	waitFor(t, func() bool {
		st := app.Content.Peek()
		return !st.Busy && !st.Loading && len(st.Screenshots) == 1
	})
	if app.Content.Peek().ScreenshotPreview != second || !app.ScreenshotPreviewOpen.Peek() {
		t.Fatalf("preview should move to remaining screenshot, state=%+v open=%v", app.Content.Peek().ScreenshotPreview, app.ScreenshotPreviewOpen.Peek())
	}

	app.RequestRemovePreviewScreenshot()
	app.ConfirmContentAction()
	waitFor(t, func() bool { return len(app.Content.Peek().Screenshots) == 0 && !app.ScreenshotPreviewOpen.Peek() })
}

func TestScreenshotPreviewClosesCleanly(t *testing.T) {
	app := NewApp()
	app.Content.Set(ContentState{
		InstanceID:             "i",
		Screenshots:            []content.Screenshot{{Name: "a.png"}},
		ScreenshotPreview:      "a.png",
		ScreenshotPreviewImage: nil,
	})
	app.CloseScreenshotPreview()
	st := app.Content.Peek()
	if st.ScreenshotPreview != "" || st.ScreenshotPreviewImage != nil || st.ScreenshotPreviewLoading || st.ScreenshotPreviewError != "" {
		t.Fatalf("preview state not cleared: %+v", st)
	}
}
