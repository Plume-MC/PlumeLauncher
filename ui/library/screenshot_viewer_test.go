package library

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func testBitmap(t *testing.T) *ui.Bitmap {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 3))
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

func TestScreenshotPreviewDialogShowsInfoActionsAndNavigation(t *testing.T) {
	a := appmodel.NewApp()
	bmp := testBitmap(t)
	a.Content.Set(appmodel.ContentState{
		InstanceID: "i1",
		Tab:        appmodel.ContentTabScreenshots,
		Screenshots: []content.Screenshot{
			{Name: "one.png", Width: 2, Height: 3, Size: 2048},
			{Name: "two.png", Width: 1920, Height: 1200, Size: 1024 * 1024},
		},
		ScreenshotImages:       map[string]*ui.Bitmap{"one.png": bmp, "two.png": bmp},
		ScreenshotPreview:      "one.png",
		ScreenshotPreviewImage: bmp,
	})
	a.ScreenshotPreviewOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Screenshot preview", "one.png", "2x3", "2.0 KB", "Copy image", "Open", "Open in folder", "Delete", "Previous screenshot", "Next screenshot", "1 of 2"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("Next screenshot"); err != nil {
		t.Fatalf("next: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"two.png", "1920x1200", "1.0 MB", "2 of 2"} {
		if !tt.HasText(want) {
			t.Fatalf("after next missing %q, texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("Previous screenshot"); err != nil {
		t.Fatalf("previous: %v", err)
	}
	tt.Frame()
	if !tt.HasText("one.png") {
		t.Fatalf("previous did not return to one.png, texts=%q", tt.Texts())
	}
	if err := tt.Click("Close preview"); err != nil {
		t.Fatalf("close preview: %v", err)
	}
	tt.Frame()
	if a.ScreenshotPreviewOpen.Peek() {
		t.Fatal("preview dialog should close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestScreenshotPreviewDialogShowsLoadingAndError(t *testing.T) {
	a := appmodel.NewApp()
	a.Content.Set(appmodel.ContentState{
		InstanceID:               "i1",
		Screenshots:              []content.Screenshot{{Name: "slow.png", Width: 800, Height: 600, Size: 4096}},
		ScreenshotPreview:        "slow.png",
		ScreenshotPreviewLoading: true,
	})
	a.ScreenshotPreviewOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"slow.png", "800x600", "4.0 KB", "Loading screenshot..."} {
		if !tt.HasText(want) {
			t.Fatalf("loading state missing %q, texts=%q", want, tt.Texts())
		}
	}
	a.Content.Update(func(st appmodel.ContentState) appmodel.ContentState {
		st.ScreenshotPreviewLoading = false
		st.ScreenshotPreviewError = "Unable to read the screenshot."
		return st
	})
	tt.Frame()
	if !tt.HasText("Preview unavailable") || !tt.HasText("Unable to read the screenshot.") {
		t.Fatalf("error state missing, texts=%q", tt.Texts())
	}
}
