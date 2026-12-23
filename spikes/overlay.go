package main

import (
	"os/exec"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/egoist/mygo/plugins/glass"
)

var (
	overlayTitle  = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	overlayBody   = s.Of(s.FontSize(13))
	panelStyle    = s.Of(s.Padding(20), s.Gap(10), s.Radius(12), s.Background(s.Palette.Surface), s.Width(360))
	sheetBackdrop = s.Of(s.Background(s.RGBA(0, 0, 0, 90)), s.Justify(s.End), s.Align(s.Stretch))
	sheetPanel    = s.Of(s.Width(560), s.Height(s.Fill), s.Padding(20), s.Gap(10), s.Background(s.Palette.Surface))
	glassSurface  = s.Of(s.Padding(16), s.Gap(8), s.Radius(12))
	translucent   = s.Of(s.Padding(16), s.Gap(8), s.Radius(12), s.Background(s.RGBA(23, 16, 22, 200)))
)

// skinPreviewDraw paints a flat skin swatch with nearest-neighbor blocks.
func skinPreviewDraw(p *ui.Painter, r ui.Rect) {
	ink := s.Palette.Accent
	half := r.W / 4
	quarter := r.H / 4
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: half, H: quarter}, ink, 0)
	p.Fill(ui.Rect{X: r.X + half, Y: r.Y, W: half, H: quarter}, ink.Alpha(0.6), 0)
	p.Fill(ui.Rect{X: r.X, Y: r.Y + quarter, W: half, H: quarter}, ink.Alpha(0.35), 0)
	p.Fill(ui.Rect{X: r.X + half, Y: r.Y + quarter, W: half, H: quarter}, ink.Alpha(0.15), 0)
}

func (a *app) overlays() {
	ui.Dialog(a.dialogOpen, func(panel ui.Element) {
		panel.Style(panelStyle)
		ui.Text("Probe dialog").Style(overlayTitle)
		ui.Text("Dialog opens, Escape closes, focus returns.").Style(overlayBody)
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			ui.Button("Close dialog").OnClick(func() { a.dialogOpen.Set(false) })
		})
	})
	ui.AlertDialog(a.alertOpen, "Minecraft is still running", "Stop Minecraft and close Plume Launcher?",
		ui.AlertButton{Label: "Keep open", OnClick: func() { a.alertResult.Set("keep-open") }},
		ui.AlertButton{Label: "Stop and close", Destructive: true, OnClick: func() { a.alertResult.Set("stop-and-close"); a.allowClose = true }},
	)
	ui.DialogBase(a.sheetOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(sheetBackdrop)
		panel.Style(sheetPanel)
		ui.Text("Instance settings").Style(overlayTitle)
		ui.Text("Sheet as right-edge Dialog: scrim, Escape, focus back.").Style(overlayBody)
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Close sheet").OnClick(func() { a.sheetOpen.Set(false) })
		})
	})
	ui.ToastViewport(func(v ui.Element) {})
	ui.Row().Style(s.Gap(10)).Children(func() {
		ui.Button("Open dialog").OnClick(func() { a.dialogOpen.Set(true) })
		ui.Button("Open sheet").OnClick(func() { a.sheetOpen.Set(true) })
		ui.Button("Ask close").OnClick(func() {
			if a.dummyRunning() {
				a.alertOpen.Set(true)
			} else {
				a.toast("Nothing running")
			}
		})
		ui.Button("Start dummy").OnClick(func() {
			a.startDummy()
			a.toast("Dummy game started")
		})
		ui.Button("Show toast").OnClick(func() { a.toast("Saved") })
	})
	ui.Row().Style(s.Gap(10)).Children(func() {
		ui.Box().Style(glassSurface).Material(glass.Glass{}).Children(func() {
			ui.Text("Glass plugin")
			ui.Text("Blur over content below").Style(overlayBody)
		})
		ui.Box().Style(translucent).Children(func() {
			ui.Text("Token translucency")
			ui.Text("Dark 0.78 over card color").Style(overlayBody)
		})
		ui.Box().Style(s.Width(96), s.Height(64)).Draw(skinPreviewDraw)
	})
}

func (a *app) toast(msg string) {
	if c := ui.Current(); c != nil {
		c.Toast(msg)
	}
}

func (a *app) dummyRunning() bool {
	return a.dummyCmd != nil && a.dummyCmd.Process != nil
}

func (a *app) startDummy() {
	if a.dummyRunning() {
		return
	}
	cmd := exec.Command("sleep", "300")
	if err := cmd.Start(); err != nil {
		return
	}
	a.dummyCmd = cmd
	var c *ui.Context
	func() {
		defer func() { _ = recover() }()
		c = ui.Current()
	}()
	go func() {
		_ = cmd.Wait()
		if c != nil {
			c.Post(func() { a.dummyCmd = nil })
		}
	}()
}

func (a *app) killDummy() {
	if a.dummyCmd != nil && a.dummyCmd.Process != nil {
		_ = a.dummyCmd.Process.Kill()
		_ = a.dummyCmd.Wait()
		a.dummyCmd = nil
	}
}

func (a *app) installCloseGuard(win *mygo.Window) {
	win.OnClose(func(e *mygo.CloseEvent) {
		if a.allowClose || e.Quitting {
			a.killDummy()
			return
		}
		if a.dummyRunning() {
			e.PreventDefault()
			a.alertOpen.Set(true)
		}
	})
}

var _ = time.Second
