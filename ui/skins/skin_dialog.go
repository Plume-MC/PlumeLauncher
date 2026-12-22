// Package skins is the Skin & Cape dialog (Fase 9 pulled forward): 3D
// figure preview (drag to rotate), upload/reset, capes, and closet.
package skins

import (
	"fmt"
	"time"

	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/internal/skinrender"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel      = s.Of(s.Width(860), s.MaxWidth(860), s.Height(s.Percent(90)), s.MaxHeight(720), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.40)}))
	header     = s.Of(s.Width(s.Fill), s.Padding(14, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	heroCol    = s.Of(s.Width(260), s.Height(s.Fill), s.Padding(16), s.Gap(10), s.Background(theme.Card), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	controls   = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.Padding(16, 20), s.Gap(16))
	sectionT   = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	noteSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	okSt       = s.Of(s.FontSize(12), s.TextColor(s.Palette.Success))
	ghostBtn   = s.Of(s.Padding(5, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Width(s.Fill), s.Height(36), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	smallBtn   = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	iconBtn    = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	modelTile  = s.Of(s.Grow(1), s.Width(0), s.Padding(10), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	modelOn    = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
	capeTile   = s.Of(s.Width(84), s.Height(96), s.Padding(8), s.Gap(4), s.Radius(8), s.Align(s.Center), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	capeOn     = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
	segBtn     = s.Of(s.Grow(1), s.Padding(5, 8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	segOn      = s.Of(s.Background(s.Palette.Accent.Alpha(0.15)), s.TextColor(s.Palette.Text))
	segOff     = s.Of(s.TextColor(s.Palette.TextMuted))
	localRow   = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(10), s.Align(s.Center), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
)

type placement struct {
	sx, sy, sw, sh float32
	dx, dy, dw     float32
}

// placements ports buildPlacements from skinRender.ts.
func placements(model, view string) (figW float32, parts []placement) {
	slim := model == "slim"
	front := view != "back"
	figureW := float32(16)
	armW := float32(4)
	if slim {
		figureW = 14
		armW = 3
	}
	bodyX := float32(int((figureW-8)/2 + 0.5))
	headX := bodyX
	legX := bodyX
	rightArmX, leftArmX := bodyX-armW, bodyX+8
	if !front {
		rightArmX, leftArmX = bodyX+8, bodyX-armW
	}
	fx := func(f float32) float32 {
		if front {
			return f
		}
		return f
	}
	_ = fx
	head := placement{sx: pick(front, 8, 24), sy: 8, sw: 8, sh: 8, dx: headX, dy: 0, dw: 8}
	body := placement{sx: pick(front, 20, 32), sy: 20, sw: 8, sh: 12, dx: bodyX, dy: 8, dw: 8}
	rArm := placement{sx: pick(front, 44, 52), sy: 20, sw: armW, sh: 12, dx: rightArmX, dy: 8, dw: armW}
	lArm := placement{sx: pick(front, 36, 44), sy: 52, sw: armW, sh: 12, dx: leftArmX, dy: 8, dw: armW}
	rLeg := placement{sx: pick(front, 4, 12), sy: 20, sw: 4, sh: 12, dx: legX, dy: 20, dw: 4}
	lLeg := placement{sx: pick(front, 20, 28), sy: 52, sw: 4, sh: 12, dx: legX + 4, dy: 20, dw: 4}
	order := []placement{rArm, rLeg, body, lLeg, head, lArm}
	if !front {
		order = []placement{lArm, lLeg, body, rLeg, head, rArm}
	}
	return figureW, order
}

func pick(front bool, f, b float32) float32 {
	if front {
		return f
	}
	return b
}

func drawFigure(bmp *ui.Bitmap, model, view string) func(*ui.Painter, ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		figW, parts := placements(model, view)
		scale := r.W / figW
		if hs := r.H / 32; hs < scale {
			scale = hs
		}
		if scale <= 0 {
			return
		}
		ox := r.X + (r.W-figW*scale)/2
		oy := r.Y + (r.H-32*scale)/2
		for _, part := range parts {
			p.ImageRegion(bmp,
				ui.Rect{X: part.sx, Y: part.sy, W: part.sw, H: part.sh},
				ui.Rect{X: ox + part.dx*scale, Y: oy + part.dy*scale, W: part.dw * scale, H: part.sh * scale})
		}
	}
}

func drawSkin3D(st appmodel.SkinState, start time.Time) func(*ui.Painter, ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		if st.SkinModel == nil {
			return
		}
		pose := skinrender.Idle(0)
		if !p.ReduceMotion() {
			pose = skinrender.Idle(time.Since(start).Seconds())
		}
		if p.Accelerated() && st.Atlas != nil {
			drawSkin3DGPU(p, r, st.SkinModel, st.Atlas, st.Yaw, st.Pitch, pose)
		} else {
			img := st.SkinModel.Render(int(r.W), int(r.H), pose, skinrender.Options{Yaw: st.Yaw, Pitch: st.Pitch, Pixel: 2})
			p.Image(ui.NewBitmap(img), r, ui.Contain)
		}
		if !p.ReduceMotion() {
			p.AnimationFrame()
		}
	}
}

func drawCape(bmp *ui.Bitmap) func(*ui.Painter, ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		scale := r.W / 10
		if hs := r.H / 16; hs < scale {
			scale = hs
		}
		if scale <= 0 {
			return
		}
		w, h := 10*scale, 16*scale
		p.ImageRegion(bmp,
			ui.Rect{X: 1, Y: 0, W: 10, H: 16},
			ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h})
	}
}

// Dialog is the Skin & Cape modal.
func Dialog(a *appmodel.App) {
	primitives.Modal(a.SkinOpen, panel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(header).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Skin & Cape").Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Text(func() string { return a.Skin.Get().Name }).Style(noteSt)
				})
				ui.ButtonBase().Label("Close skin and cape editor").Style(iconBtn).OnClick(func() { a.CloseSkinCape() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
				})
			})
			ui.DynamicOn(func() string { return skinSignature(a) }, func(string) {
				body(a)
			})
		})
	})
}

func skinSignature(a *appmodel.App) string {
	st := a.Skin.Get()
	sig := fmt.Sprintf("%s|%s|%s|%v|%d|%d|%d|%s|%s|%s", st.Busy, st.Model, st.View, st.Preview != nil, st.PreviewVer, st.ModelVer, st.LocalVer, st.Error, st.LoadError, st.Toast)
	if st.Appearance != nil && st.Appearance.Profile != nil {
		sig += "|"
		if sk := st.Appearance.Profile.ActiveSkin(); sk != nil {
			sig += sk.ID
		}
		sig += "|" + itoa(len(st.Appearance.Profile.Capes)) + "|" + itoa(len(st.CapeImages))
		if st.Appearance.Profile.ActiveSkin() != nil {
			sig += "|skin"
		}
	}
	if st.Appearance != nil {
		sig += "|" + itoa(len(st.Appearance.LocalSkins))
	}
	return sig
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func body(a *appmodel.App) {
	st := a.Skin.Peek()
	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
		hero(a, st)
		ui.ScrollView().Style(controls).Children(func() {
			modelSection(a, st)
			uploadSection(a, st)
			capesSection(a, st)
			localSection(a, st)
			ui.Show(func() bool { return a.Skin.Get().Error != "" }, func() {
				ui.Text(func() string { return a.Skin.Peek().Error }).Style(errSt)
			})
			ui.Show(func() bool { return a.Skin.Get().Toast != "" }, func() {
				ui.Text(func() string { return a.Skin.Peek().Toast }).Style(okSt)
			})
		})
	})
}

func hero(a *appmodel.App, st appmodel.SkinState) {
	dragging := false
	var lastX, lastY float32
	start := time.Now()
	ui.Column().Style(heroCol).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(300), s.Align(s.Center), s.Justify(s.Center)).OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					dragging = true
					lastX, lastY = ev.X, ev.Y
				}
			case ui.PointerMove:
				if dragging {
					cur := a.Skin.Peek()
					a.SetSkinYawPitch(cur.Yaw+(ev.X-lastX)*0.01, cur.Pitch+(ev.Y-lastY)*0.008)
					lastX, lastY = ev.X, ev.Y
				}
			case ui.PointerRelease, ui.PointerCancel:
				dragging = false
			}
		}).Children(func() {
			if st.LoadError != "" {
				ui.Text(st.LoadError).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			} else if st.SkinModel != nil {
				ui.Dynamic(func() {
					cur := a.Skin.Get()
					ui.Box().Style(s.Width(240), s.Height(300)).Draw(drawSkin3D(cur, start))
				})
			} else if st.Busy == "load" {
				ui.Box().Style(s.Width(80), s.Height(160), s.Radius(8), s.Background(s.Palette.SurfaceHover))
			} else {
				ui.Text("No custom skin yet. Upload one to get started.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		})
		ui.Show(func() bool { return st.SkinModel != nil }, func() {
			ui.Text("Drag to rotate").Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.Width(s.Fill)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Padding(4), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
			segBtnUI("Front", st.View == "front", func() { a.SetSkinView("front") })
			segBtnUI("Back", st.View == "back", func() { a.SetSkinView("back") })
		})
		if st.Model == "slim" {
			ui.Text("Slim (Alex) model").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		} else {
			ui.Text("Classic (Steve) model").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
		if st.Appearance != nil && st.Appearance.Profile != nil && st.Appearance.Profile.ActiveSkin() != nil {
			ui.ButtonBase().Label("Reset to default skin").Style(s.Of(ghostBtn, s.Width(s.Fill))).Disabled(func() bool {
				return a.Skin.Get().WriteBusy()
			}).OnClick(func() { a.ResetSkinNF() }).Children(func() {
				ui.Text(func() string {
					if a.Skin.Get().Busy == "reset" {
						return "Resetting..."
					}
					return "Reset to default skin"
				})
			})
		}
	})
}

func segBtnUI(label string, active bool, fn func()) {
	st := segOff
	if active {
		st = segOn
	}
	ui.ButtonBase().Label(label).Style(segBtn, st).OnClick(fn).Children(func() {
		ui.Text(label)
	})
}

func modelSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("MODEL").Style(sectionT)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			modelTileUI(a, st, "classic", "Classic", "Wide arms")
			modelTileUI(a, st, "slim", "Slim", "Slim arms")
		})
		ui.Text("Applies to the preview and your next skin upload.").Style(noteSt)
	})
}

func modelTileUI(a *appmodel.App, st appmodel.SkinState, id, title, sub string) {
	tileSt := modelTile
	if st.Model == id {
		tileSt = s.Of(modelTile, modelOn)
	}
	ui.ButtonBase().Label(title).Style(tileSt).OnClick(func() { a.SetSkinModel(id) }).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Medium))
			ui.Text(sub).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func uploadSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("CUSTOM SKIN").Style(sectionT)
		ui.ButtonBase().Label("Select File").Style(primaryBtn).Disabled(func() bool {
			return a.Skin.Get().WriteBusy()
		}).OnClick(func() { pickSkinFile(a) }).Children(func() {
			ui.Icon(assets.Icon("upload")).Style(s.Width(14), s.Height(14))
			ui.Text(func() string {
				if a.Skin.Get().Busy == "upload" {
					return "Uploading..."
				}
				return "Select File"
			})
		})
		ui.Text("PNG, 64x64 (or legacy 64x32). Applies to Minecraft: Java Edition.").Style(noteSt)
	})
}

func pickSkinFile(a *appmodel.App) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   "Pick skin PNG",
			Filters: []mygo.FileFilter{{Name: "PNG images", Extensions: []string{"png"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		a.PostUI(func() { a.UploadSkinFile(path) })
	}()
}

func capesSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("CAPES").Style(sectionT)
		if st.Appearance == nil || st.Appearance.Profile == nil || len(st.Appearance.Profile.Capes) == 0 {
			ui.Text("No capes owned yet.").Style(noteSt)
			return
		}
		equipped := ""
		for _, cape := range st.Appearance.Profile.Capes {
			if cape.State == "ACTIVE" {
				equipped = cape.ID
			}
		}
		tiles := []struct {
			id    string
			label string
			cape  *capeRef
		}{}
		_ = tiles
		// rows of 4 like the Wails grid
		capes := st.Appearance.Profile.Capes
		rows := [][]capeItem{}
		row := []capeItem{{id: "", label: "No Cape"}}
		for _, cape := range capes {
			row = append(row, capeItem{id: cape.ID, label: cape.Alias, url: cape.URL})
			if len(row) == 4 {
				rows = append(rows, row)
				row = nil
			}
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
		for _, r := range rows {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				for _, item := range r {
					it := item
					capeTileUI(a, st, it, equipped)
				}
			})
		}
	})
}

type capeRef struct{ id string }
type capeItem struct {
	id, label, url string
}

func capeTileUI(a *appmodel.App, st appmodel.SkinState, item capeItem, equipped string) {
	tileSt := capeTile
	selected := equipped == item.id
	if selected {
		tileSt = s.Of(capeTile, capeOn)
	}
	ui.ButtonBase().Label(item.label).Style(tileSt).Disabled(func() bool {
		return a.Skin.Get().WriteBusy()
	}).OnClick(func() {
		if item.id == "" {
			a.HideCapeNF()
		} else {
			a.EquipCapeNF(item.id)
		}
	}).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			if bmp := st.CapeImages[item.id]; bmp != nil && item.id != "" {
				ui.Box().Style(s.Width(40), s.Height(56)).Draw(drawCape(bmp))
			} else {
				ui.Text(item.label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			}
			if item.id != "" {
				ui.Text(item.label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}

func localSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("SAVED SKINS").Style(sectionT)
		if st.Appearance == nil || len(st.Appearance.LocalSkins) == 0 {
			ui.Text("Uploaded skins are saved here for reuse.").Style(noteSt)
			return
		}
		for _, entry := range st.Appearance.LocalSkins {
			e := entry
			ui.Row().Style(localRow).Children(func() {
				if bmp := st.LocalImages[e.TextureKey]; bmp != nil {
					ui.Box().Style(s.Width(36), s.Height(48)).Draw(drawFigure(bmp, e.Variant, "front"))
				} else {
					ui.Box().Style(s.Width(36), s.Height(48), s.Radius(6), s.Background(s.Palette.SurfaceHover))
				}
				ui.Column().Style(s.Gap(1), s.Grow(1), s.Width(0)).Children(func() {
					ui.Text(e.Variant).Style(s.FontSize(12), s.FontWeight(s.Medium))
					ui.Text(e.SavedAt.Format("2006-01-02")).Style(noteSt)
				})
				ui.ButtonBase().Label("Use skin").Style(smallBtn).Disabled(func() bool {
					return a.Skin.Get().WriteBusy()
				}).OnClick(func() { a.ApplyLocalSkin(e) }).Children(func() {
					ui.Text("Use")
				})
				ui.ButtonBase().Label("Delete saved skin").Style(iconBtnSm()).Disabled(func() bool {
					return a.Skin.Get().WriteBusy()
				}).OnClick(func() { a.DeleteLocalSkin(e.TextureKey) }).Children(func() {
					ui.Icon(assets.Icon("trash")).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		}
	})
}

func iconBtnSm() s.Attr {
	return s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
}

var _ = services.Appearance{}
