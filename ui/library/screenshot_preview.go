package library

import (
	"fmt"

	"plumelauncher/assets"
	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shotPanel    = s.Of(s.Width(980), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(90)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	shotHead     = s.Of(s.Width(s.Fill), s.Padding(14, 18, 8, 18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	shotStage    = s.Of(s.Grow(1), s.Height(0), s.Width(s.Fill), s.Padding(0, 18), s.Radius(12), s.Background(s.RGBA(0, 0, 0, 0.35)), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip))
	shotInfo     = s.Of(s.Width(s.Fill), s.Padding(10, 18), s.Gap(8))
	shotMetaCard = s.Of(s.Width(s.Fill), s.Padding(10, 12), s.Gap(3), s.Radius(10), s.Background(theme.MetaStrip))
	shotThumb    = s.Of(s.Width(64), s.Height(40), s.Radius(6), s.Overflow(s.Clip), s.NoShrink(true), s.Padding(0), s.BorderWidth(2), s.BorderColor(s.Transparent), primitives.LuxeAnimate)
	shotThumbOn  = s.Of(shotThumb, s.BorderColor(s.Palette.Accent))
	shotFoot     = s.Of(s.Width(s.Fill), s.Padding(8, 18, 14, 18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	shotBtn      = s.Of(s.Height(36), s.Padding(6, 14), s.Radius(9), s.FontSize(13))
	shotNote     = s.Of(s.FontSize(12), s.TextColor(s.Palette.Success))
	shotStageTxt = s.Of(s.FontSize(13), s.TextColor(theme.OnBanner), s.TextAlign(s.Center))
	shotStageErr = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
)

func screenshotPreviewSignature(st appmodel.ContentState) string {
	hasImage := false
	if st.ScreenshotPreviewImage != nil {
		hasImage = true
	}
	return fmt.Sprintf("%s|%d|%v|%s|%v|%v|%v|%s|%d",
		st.ScreenshotPreview, st.ScreenshotPreviewSeq, st.ScreenshotPreviewLoading,
		st.ScreenshotPreviewError, hasImage, st.ScreenshotPreviewNotice,
		st.ScreenshotPreviewBusy, st.InstanceID, len(st.Screenshots))
}

// ScreenshotPreviewDialog is the full screenshot viewer opened from the
// Screenshots tab: large preview, previous/next navigation, thumbnail
// strip, metadata, and copy/open/reveal/delete actions.
func ScreenshotPreviewDialog(a *appmodel.App) {
	if a.Content == nil || a.ScreenshotPreviewOpen == nil {
		return
	}
	primitives.Modal(a.ScreenshotPreviewOpen, shotPanel, func() {
		ui.DynamicOn(func() string { return screenshotPreviewSignature(a.Content.Get()) }, func(string) {
			shot, ok := a.ScreenshotPreview()
			if !ok {
				return
			}
			st := a.Content.Peek()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				shotPreviewHeader(a, shot)
				shotPreviewStage(st)
				shotPreviewThumbs(a, st)
				shotPreviewInfo(st, shot)
				shotPreviewFooter(a, shot)
			})
		})
	})
}

func shotPreviewHeader(a *appmodel.App, shot content.Screenshot) {
	ui.Row().Style(shotHead).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text("Screenshot preview").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
			ui.Text(shot.Name).Style(s.FontSize(18), s.FontWeight(s.Bold), s.MaxLines(1))
		})
		primitives.Button("Close preview", primitives.ButtonGhost).Style(shotBtn).OnClick(func() { a.CloseScreenshotPreview() })
	})
}

func shotPreviewStage(st appmodel.ContentState) {
	ui.Box().Style(shotStage).Children(func() {
		ui.Show(func() bool { return st.ScreenshotPreviewLoading }, func() {
			ui.Text("Loading screenshot...").Style(shotStageTxt)
		})
		ui.Show(func() bool { return st.ScreenshotPreviewError != "" && !st.ScreenshotPreviewLoading }, func() {
			ui.Column().Style(s.Gap(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("Preview unavailable").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(theme.OnBanner))
				ui.Text(st.ScreenshotPreviewError).Style(shotStageErr)
			})
		})
		ui.Show(func() bool {
			return st.ScreenshotPreviewImage != nil && !st.ScreenshotPreviewLoading && st.ScreenshotPreviewError == ""
		}, func() {
			img := st.ScreenshotPreviewImage
			ui.Image(func() ui.ImageSource { return img }).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
		if st.ScreenshotPreviewImage == nil && !st.ScreenshotPreviewLoading && st.ScreenshotPreviewError == "" {
			ui.Text("No preview available.").Style(shotStageTxt)
		}
	})
}

func shotPreviewThumbs(a *appmodel.App, st appmodel.ContentState) {
	if len(st.Screenshots) <= 1 {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(8, 18, 0, 18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		primitives.Button("Previous screenshot", primitives.ButtonSoft).Style(shotBtn).OnClick(func() { a.StepScreenshotPreview(-1) })
		ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(48)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				for _, sshot := range st.Screenshots {
					current := sshot
					primitives.ButtonContent("Preview "+current.Name, primitives.ButtonSoft, func() {
						if bmp := st.ScreenshotImages[current.Name]; bmp != nil {
							ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						} else {
							ui.Text("Image").Style(s.FontSize(9), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
						}
					}).Style(s.Dynamic(func() s.Attr {
						if a.Content.Get().ScreenshotPreview == current.Name {
							return shotThumbOn
						}
						return shotThumb
					})).OnClick(func() { a.SelectScreenshotPreview(current.Name) })
				}
			})
		})
		primitives.Button("Next screenshot", primitives.ButtonSoft).Style(shotBtn).OnClick(func() { a.StepScreenshotPreview(1) })
	})
}

func shotPreviewInfo(st appmodel.ContentState, shot content.Screenshot) {
	meta := []string{}
	if shot.Width > 0 && shot.Height > 0 {
		meta = append(meta, fmt.Sprintf("%dx%d", shot.Width, shot.Height))
	} else {
		meta = append(meta, "Resolution unknown")
	}
	meta = append(meta, formatBytes(shot.Size))
	if !shot.ModTime.IsZero() {
		meta = append(meta, shot.ModTime.Format("2006-01-02 15:04"))
	}
	ui.Column().Style(shotInfo).Children(func() {
		ui.Column().Style(shotMetaCard).Children(func() {
			ui.Text(shot.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
			ui.Text(joinMeta(meta)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Show(func() bool { return st.ScreenshotPreviewNotice != "" }, func() {
			ui.Text(st.ScreenshotPreviewNotice).Style(shotNote)
		})
	})
}

func joinMeta(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " · "
		}
		out += p
	}
	return out
}

func shotPreviewFooter(a *appmodel.App, shot content.Screenshot) {
	ui.Row().Style(shotFoot).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			primitives.ButtonContent("Copy image", primitives.ButtonPrimary, func() {
				ui.Icon(assets.Icon("copy")).Style(s.Width(15), s.Height(15))
				ui.Text("Copy image")
			}).Style(shotBtn).Disabled(func() bool {
				return a.Content.Get().ScreenshotPreviewBusy || a.Content.Get().ScreenshotPreviewImage == nil
			}).OnClick(func() { a.CopyScreenshotToClipboard() })
			primitives.Button("Open", primitives.ButtonSoft).Style(shotBtn).OnClick(func() { a.OpenScreenshotFromPreview() })
			primitives.Button("Open in folder", primitives.ButtonSoft).Style(shotBtn).OnClick(func() { a.RevealScreenshotFromPreview() })
			primitives.Button("Delete", primitives.ButtonDangerGhost).Style(shotBtn).Disabled(func() bool {
				return a.Content.Get().Busy
			}).OnClick(func() { a.RequestRemovePreviewScreenshot() })
		})
		ui.Text(func() string {
			idx := 1
			for i, s := range a.Content.Get().Screenshots {
				if s.Name == shot.Name {
					idx = i + 1
					break
				}
			}
			return fmt.Sprintf("%d of %d", idx, len(a.Content.Get().Screenshots))
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
