// Package skins is the Skin & Cape dialog: 3D studio stage, staged skin
// preview, cloakroom, and saved-skin closet.
package skins

import (
	"fmt"
	"time"

	"plumelauncher/assets"
	"plumelauncher/internal/skinrender"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel      = s.Of(s.Width(1160), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(90)), s.MaxHeight(840), s.Radius(18), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	header     = s.Of(s.Width(s.Fill), s.Padding(18, 28), s.Align(s.Center), s.Justify(s.SpaceBetween))
	headerSub  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	bodyRow    = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	stageCol   = s.Of(s.Width(432), s.Height(s.Fill), s.Padding(22), s.Gap(12), s.Background(theme.Sidebar))
	stageMeta  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	rightCol   = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(22, 28), s.Gap(14))
	scrollBody = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	content    = s.Of(s.Width(s.Fill), s.Gap(20))
	section    = s.Of(s.Width(s.Fill), s.Gap(10))
	sectionTtl = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	noteSt     = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	okSt       = s.Of(s.FontSize(13), s.TextColor(s.Palette.Success))
	iconBtn    = s.Of(s.Width(40), s.Height(40), s.Radius(20), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	iconBtnSm  = s.Of(s.Width(36), s.Height(36), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	ghostBtn   = s.Of(s.Height(42), s.Padding(10, 18), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	secondaryBtn = s.Of(s.Height(44), s.Padding(10, 18), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	primaryBtn = s.Of(s.Height(44), s.Padding(10, 22), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: s.Palette.Accent.Alpha(0.30)})), s.Pressed(s.Y(0), s.Scale(0.97)))
	smallBtn = s.Of(s.Height(36), s.Padding(6, 14), s.Radius(9), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Semibold), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	segRow = s.Of(s.Width(s.Fill), s.Gap(4), s.Padding(4), s.Radius(12), s.Background(theme.MetaStrip))
	segBtn = s.Of(s.Grow(1), s.Height(38), s.Padding(8, 12), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Pressed(s.Scale(0.97)))
	segOn     = s.Of(s.Background(theme.Strip), s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
	modelTile = s.Of(s.Grow(1), s.Padding(14, 16), s.Radius(14), s.Gap(8), s.Align(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.99)))
	modelOn  = s.Of(s.Background(theme.Strip))
	capeTile = s.Of(s.Width(96), s.Height(116), s.Padding(10), s.Gap(6), s.Radius(14), s.Align(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.98)))
	capeOn    = s.Of(s.Background(theme.Strip))
	capeLabel = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
	capeMuted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	localRow  = s.Of(s.Width(s.Fill), s.Padding(10, 12), s.Gap(12), s.Align(s.Center), s.Radius(12), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.995)))
	localOn   = s.Of(s.Background(theme.Strip))
	badgeSt   = s.Of(s.Padding(2, 8), s.Radius(10), s.FontSize(11), s.FontWeight(s.Semibold), s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent))
	actionBar = s.Of(s.Width(s.Fill), s.Padding(14, 16), s.Radius(14), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Background(theme.MetaStrip))
	grid      = s.Of(s.Width(s.Fill), s.Columns(s.RepeatAutoFill(s.Fr(1).Min(250))), s.Gap(18), s.Align(s.Stretch))
	emptyBox  = s.Of(s.Width(s.Fill), s.Padding(24, 20), s.Radius(14), s.Background(theme.MetaStrip), s.Align(s.Center), s.Justify(s.Center))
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
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text("Skin & Cape").Style(s.FontSize(22), s.FontWeight(s.Bold))
					ui.Text(func() string { return a.Skin.Get().Name }).Style(headerSub)
				})
				ui.ButtonBase().Label("Close skin and cape editor").Style(iconBtn).OnClick(func() { a.CloseSkinCape() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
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
	_ = st.PreviewCapeID()
	sig := fmt.Sprintf("%s|%s|%s|%v|%s|%s|%d|%d|%d|%s|%s|%s", st.Busy, st.Model, st.View, st.Draft, st.DraftKey, st.BackupKey, st.PreviewVer, st.ModelVer, st.LocalVer, st.Error, st.LoadError, st.Toast)
	if st.Appearance != nil && st.Appearance.Profile != nil {
		sig += "|"
		if sk := st.Appearance.Profile.ActiveSkin(); sk != nil {
			sig += sk.ID
		}
		sig += "|" + itoa(len(st.Appearance.Profile.Capes)) + "|" + itoa(len(st.CapeImages)) + itoa(len(st.CapePixels))
		for _, cape := range st.Appearance.Profile.Capes {
			if cape.State == "ACTIVE" {
				sig += "|cape:" + cape.ID
			}
		}
	}
	if st.Appearance != nil {
		for _, entry := range st.Appearance.LocalSkins {
			sig += "|local:" + entry.TextureKey
		}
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
	ui.Row().Style(bodyRow).Children(func() {
		stage(a, st)
		ui.Column().Style(rightCol).Children(func() {
			ui.ScrollView().Style(scrollBody).Children(func() {
				ui.Column().Style(content).Children(func() {
					modelSection(a, st)
					importSection(a, st)
					ui.Box().Style(grid).Children(func() {
						capesSection(a, st)
						savedSection(a, st)
					})
				})
			})
			actionBarUI(a, st)
		})
	})
}

func stage(a *appmodel.App, st appmodel.SkinState) {
	dragging := false
	var lastX, lastY float32
	start := time.Now()
	ui.Column().Style(stageCol).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.MinHeight(180), s.Radius(16), s.Background(theme.MetaStrip)).OnPointer(func(ev ui.PointerEvent) {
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
				ui.Text(st.LoadError).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.MaxLines(3))
			} else if st.SkinModel != nil {
				ui.Dynamic(func() {
					cur := a.Skin.Get()
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(drawSkin3D(cur, start))
				})
			} else if st.Busy == "load" {
				ui.Box().Style(s.Width(96), s.Height(180), s.Radius(12), s.Background(s.Palette.SurfaceHover))
			} else {
				ui.Text("No custom skin yet. Upload one to get started.").Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxLines(3)))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			label := "Classic (Steve) model"
			if st.Model == "slim" {
				label = "Slim (Alex) model"
			}
			ui.Text(label).Style(stageMeta)
			ui.Show(func() bool { return st.SkinModel != nil }, func() {
				ui.Text("Drag to rotate").Style(stageMeta)
			})
		})
		ui.Row().Style(segRow).Children(func() {
			segBtnUI("Front", st.View == "front", func() { a.SetSkinView("front") })
			segBtnUI("Back", st.View == "back", func() { a.SetSkinView("back") })
		})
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
	st := s.Of(segBtn)
	if active {
		st = s.Of(segBtn, segOn)
	}
	ui.ButtonBase().Label(label).Style(st).OnClick(fn).Children(func() {
		ui.Text(label)
	})
}

func modelSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(section).Children(func() {
		ui.Text("Model").Style(sectionTtl)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			modelTileUI(a, st, "classic", "Classic", "Wide arms")
			modelTileUI(a, st, "slim", "Slim", "Slim arms")
		})
		ui.Text("Changes how the figure looks now, and how the next skin you apply will fit.").Style(noteSt)
	})
}

func modelTileUI(a *appmodel.App, st appmodel.SkinState, id, title, sub string) {
	tileSt := modelTile
	if st.Model == id {
		tileSt = s.Of(modelTile, modelOn)
	}
	ui.ButtonBase().Label(title).Style(tileSt).OnClick(func() { a.SetSkinModel(id) }).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Semibold))
				ui.Text(sub).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Show(func() bool { return st.Model == id }, func() {
				ui.Icon(assets.Icon("check")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
			})
		})
	})
}

func importSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(section).Children(func() {
		ui.Text("Custom skin").Style(sectionTtl)
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label("Select File").Style(secondaryBtn, s.NoShrink(true)).Disabled(func() bool {
				return a.Skin.Get().WriteBusy()
			}).OnClick(func() { pickSkinFile(a) }).Children(func() {
				ui.Icon(assets.Icon("upload")).Style(s.Width(16), s.Height(16))
				ui.Text(func() string {
					if a.Skin.Get().Busy == "upload" {
						return "Saving..."
					}
					return "Select File"
				})
			})
			ui.Text("PNG skin, 64×64 or legacy 64×32. Picking a file only shows a preview — nothing is saved or changed until you apply.").Style(noteSt, s.Grow(1), s.MinWidth(0))
		})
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
	ui.Column().Style(section).Children(func() {
		ui.Text("Capes").Style(sectionTtl)
		if st.Appearance == nil || st.Appearance.Profile == nil || len(st.Appearance.Profile.Capes) == 0 {
			ui.Box().Style(emptyBox).Children(func() {
				ui.Text("No capes yet. Capes you own from Minecraft will appear here.").Style(noteSt)
			})
			return
		}
		equipped := ""
		for _, cape := range st.Appearance.Profile.Capes {
			if cape.State == "ACTIVE" {
				equipped = cape.ID
			}
		}
		items := []capeItem{{id: "", label: "No Cape"}}
		for _, cape := range st.Appearance.Profile.Capes {
			items = append(items, capeItem{id: cape.ID, label: cape.Alias, url: cape.URL})
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Wrap(true)).Children(func() {
			for _, item := range items {
				it := item
				capeTileUI(a, st, it, equipped)
			}
		})
	})
}

type capeItem struct {
	id, label, url string
}

func capeTileUI(a *appmodel.App, st appmodel.SkinState, item capeItem, equipped string) {
	cur := a.Skin.Peek()
	staged := cur.PreviewCapeID() == item.id
	selected := equipped == item.id
	tileSt := capeTile
	if staged || selected {
		tileSt = s.Of(capeTile, capeOn)
	}
	ui.ButtonBase().Label(item.label).Style(tileSt).Disabled(func() bool {
		return a.Skin.Get().WriteBusy()
	}).OnClick(func() {
		if item.id == "" {
			a.PreviewNoCape()
		} else {
			a.PreviewCape(item.id)
		}
	}).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			if bmp := st.CapeImages[item.id]; bmp != nil && item.id != "" {
				ui.Box().Style(s.Width(50), s.Height(68)).Draw(drawCape(bmp))
			} else if item.id == "" {
				ui.Box().Style(s.Width(50), s.Height(68), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(assets.Icon("eye-off")).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted))
				})
			} else {
				ui.Box().Style(s.Width(50), s.Height(68), s.Radius(8), s.Background(s.Palette.SurfaceHover))
			}
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				labelStyle := capeMuted
				if a.Skin.Peek().PreviewCapeID() == item.id || selected {
					labelStyle = capeLabel
				}
				ui.Text(item.label).Style(labelStyle, s.MaxLines(1))
				if selected && a.Skin.Peek().PreviewCapeID() != item.id {
					ui.Icon(assets.Icon("check")).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent))
				}
				if a.Skin.Peek().PreviewCapeID() == item.id && selected {
					ui.Text("Worn").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				} else if a.Skin.Peek().PreviewCapeID() == item.id {
					ui.Text("Trying on").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	})
}

func savedSection(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(section).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Text("Saved skins").Style(sectionTtl)
			ui.Show(func() bool {
				return st.Appearance != nil && st.Appearance.Profile != nil && st.Appearance.Profile.ActiveSkin() != nil
			}, func() {
				ui.ButtonBase().Label("Backup current skin").Style(smallBtn).Disabled(func() bool {
					return a.Skin.Get().WriteBusy()
				}).OnClick(func() { a.BackupSkin() }).Children(func() {
					ui.Icon(assets.Icon("download")).Style(s.Width(14), s.Height(14))
					ui.Text("Backup")
				})
			})
		})
		if st.Appearance == nil || len(st.Appearance.LocalSkins) == 0 {
			ui.Box().Style(emptyBox).Children(func() {
				ui.Text("Skins you choose to keep will live here. Previews are never saved automatically.").Style(noteSt)
			})
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, entry := range st.Appearance.LocalSkins {
				e := entry
				rowSt := localRow
				if st.DraftKey == e.TextureKey {
					rowSt = s.Of(localRow, localOn)
				}
				ui.Row().Style(rowSt).Children(func() {
					if bmp := st.LocalImages[e.TextureKey]; bmp != nil {
						ui.Box().Style(s.Width(38), s.Height(50)).Draw(drawFigure(bmp, e.Variant, "front"))
					} else {
						ui.Box().Style(s.Width(38), s.Height(50), s.Radius(8), s.Background(s.Palette.SurfaceHover))
					}
					ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
							ui.Text(e.Variant).Style(s.FontSize(14), s.FontWeight(s.Semibold))
							if st.BackupKey == e.TextureKey {
								ui.Text("Backed up").Style(badgeSt)
							}
							if st.DraftKey == e.TextureKey {
								ui.Text("Trying it on").Style(badgeSt)
							}
						})
						ui.Text(e.SavedAt.Format("2006-01-02")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
					ui.ButtonBase().Label("Preview " + e.Variant + " skin").Style(smallBtn).Disabled(func() bool {
						return a.Skin.Get().WriteBusy()
					}).OnClick(func() { a.PreviewLocalSkin(e) }).Children(func() {
						ui.Text("Preview")
					})
					ui.ButtonBase().Label("Delete saved skin").Style(iconBtnSm).Disabled(func() bool {
						return a.Skin.Get().WriteBusy()
					}).OnClick(func() { a.DeleteLocalSkin(e.TextureKey) }).Children(func() {
						ui.Icon(assets.Icon("trash")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
		})
	})
}

func actionBarUI(a *appmodel.App, st appmodel.SkinState) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Show(func() bool { return a.Skin.Get().Error != "" }, func() {
			ui.Text(func() string { return a.Skin.Get().Error }).Style(errSt)
		})
		ui.Show(func() bool { return a.Skin.Get().Toast != "" }, func() {
			ui.Text(func() string { return a.Skin.Get().Toast }).Style(okSt)
		})
		ui.Row().Style(actionBar).Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					cur := a.Skin.Get()
					if cur.PendingChanges() {
						switch {
						case cur.Draft && cur.PreviewCapeStaged():
							return "Just a preview — your skin and cape are still unchanged."
						case cur.Draft:
							return "Just a preview — your current skin is still on."
						default:
							return "Just a preview — your current cape is still on."
						}
					}
					return "This is what everyone sees in Minecraft right now."
				}).Style(s.FontSize(14), s.FontWeight(s.Medium))
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Show(func() bool { return a.Skin.Get().PendingChanges() }, func() {
					ui.ButtonBase().Label("Discard preview").Style(ghostBtn).Disabled(func() bool {
						return a.Skin.Get().WriteBusy()
					}).OnClick(func() { a.DiscardSkinDraft() }).Children(func() {
						ui.Text("Discard")
					})
				})
				ui.ButtonBase().Label("Apply changes").Style(primaryBtn).Disabled(func() bool {
					cur := a.Skin.Get()
					return !cur.PendingChanges() || cur.WriteBusy()
				}).OnClick(func() { a.ApplyDraftSkin() }).Children(func() {
					ui.Text(func() string {
						if a.Skin.Get().Busy == "apply" {
							return "Applying…"
						}
						return "Apply changes"
					})
				})
			})
		})
	})
}
