package library

import (
	"strings"

	"plumelauncher/assets"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"

	"github.com/egoist/mygo/plugins/glass"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sheetBackdrop = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Align(s.Stretch), s.Background(s.RGBA(0, 0, 0, 0.50)))
	sheetPanel    = s.Of(s.Width(640), s.Height(s.Fill), s.Background(s.Palette.Background), s.Direction(s.Vertical), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	sheetHead     = s.Of(s.Width(s.Fill), s.Padding(14, 20), s.Gap(12), s.Align(s.Start), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	sheetScroll   = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Padding(16, 20), s.Gap(18))
	sheetFoot     = s.Of(s.Width(s.Fill), s.Padding(10, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	sectionTitle  = s.Of(s.FontSize(13), s.FontWeight(s.Bold))
	fieldStack    = s.Of(s.Gap(4))
	smallBtn      = s.Of(s.Padding(5, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	smallGhost    = s.Of(s.Padding(5, 10), s.Radius(6), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)))
	dangerBtn     = s.Of(smallGhost, s.TextColor(s.Palette.Danger))
)

// DeleteDialog is the destructive AlertDialog for deleting an instance.
func DeleteDialog(a *appmodel.App) {
	ui.AlertDialog(a.DeleteOpen, "Delete instance?",
		func() string {
			d := a.Delete.Get()
			msg := "This permanently removes " + d.Name + " and its isolated game files."
			if d.Error != "" {
				msg += "\n" + d.Error
			}
			return msg
		},
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.CancelDelete() }},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() { a.ConfirmDelete() }},
	)
}

// DetailSheet is the right-edge settings sheet for one instance
// (Wails InstanceDetailSheet as a custom DialogBase).
func DetailSheet(a *appmodel.App) {
	// Same backdrop/Escape guard as Settings: reopen a dirty sheet
	// behind its discard confirmation instead of dropping the draft.
	ui.Watch(func() bool { return a.DetailOpen.Get() }, func(open bool, _ bool) {
		if !open && a.Detail.Peek().Open && appmodel.DetailDirty(a.Detail.Peek()) {
			a.DetailOpen.Set(true)
			a.AskDiscard()
		}
	})
	ui.DialogBase(a.DetailOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(sheetBackdrop).Material(glass.Blur{Radius: 12})
		panel.Style(sheetPanel, primitives.PanelAnimate, s.Enter(s.X(56), s.Opacity(0)), s.Exit(s.X(56), s.Opacity(0)))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			detailHead(a)
			ui.ScrollView().Style(sheetScroll).Children(func() {
				renameSection(a)
				iconSection(a)
				settingsSection(a)
				ui.Show(func() bool { return a.Detail.Get().Error != "" }, func() {
					ui.Text(func() string { return a.Detail.Get().Error }).Style(errText)
				})
			})
			detailFoot(a)
		})
	})
	DiscardDialog(a)
}

func detailHead(a *appmodel.App) {
	ui.Row().Style(sheetHead).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.DynamicOn(func() string { return a.Detail.Get().Loader }, func(loader string) {
				ui.Image(assets.LoaderIcon(loader)).Style(s.Width(40), s.Height(40), s.Radius(8))
			})
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text(func() string { return a.Detail.Get().Name }).Style(s.FontSize(15), s.FontWeight(s.Bold))
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return a.Detail.Get().MCVersion }).Style(mono)
					ui.Text(func() string { return strings.ToLower(a.Detail.Get().Loader) }).Style(s.Dynamic(func() s.Attr {
						return chipLoader(instancesLoader(a.Detail.Get().Loader))
					}))
					ui.Text(func() string { return stateLabelText(a.Detail.Get().State) }).Style(s.Dynamic(func() s.Attr {
						return chipState(instancesState(a.Detail.Get().State))
					}))
				})
			})
		})
		ui.ButtonBase().Label("Close instance details").Style(iconBtn).OnClick(func() {
			if appmodel.DetailDirty(a.Detail.Peek()) {
				a.AskDiscard()
				return
			}
			a.CloseDetail()
		}).Children(func() {
			ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
		})
	})
}

func renameSection(a *appmodel.App) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text("Name").Style(fieldLabel)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			rn := ui.NewSignal(a.Detail.Peek().RenameDraft)
			ui.Watch(func() string { return rn.Get() }, func(v string, _ string) {
				a.Detail.Update(func(d appmodel.DetailState) appmodel.DetailState {
					if d.RenameDraft != v {
						d.RenameDraft = v
					}
					return d
				})
			})
			ui.Watch(func() string { return a.Detail.Get().RenameDraft }, func(v string, _ string) {
				if rn.Peek() != v {
					rn.Set(v)
				}
			})
			el := ui.TextInputBase(rn)
			el.Element.Style(s.Width(280), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			el.Label("Instance name").Placeholder("Instance name")
			ui.ButtonBase().Label("Rename instance").Style(smallBtn).Disabled(func() bool {
				d := a.Detail.Get()
				return d.RenameBusy || strings.TrimSpace(d.RenameDraft) == ""
			}).OnClick(func() { a.RenameDetail() }).Children(func() {
				ui.Text("Rename")
			})
		})
		ui.Show(func() bool { return a.Detail.Get().RenameError != "" }, func() {
			ui.Text(func() string { return a.Detail.Get().RenameError }).Style(errText)
		})
	})
}

func iconSection(a *appmodel.App) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text("Instance icon").Style(fieldLabel)
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			icon := a.Store.SelectFunc(func(m *appmodel.Model) *ui.Bitmap {
				if m.Icons == nil {
					return nil
				}
				return m.Icons[a.Detail.Get().ID]
			}, func(x, y *ui.Bitmap) bool { return x == y })
			ui.DynamicOn(func() bool { return icon.Get() != nil }, func(has bool) {
				if has {
					ui.Image(icon.Peek()).Style(s.Width(44), s.Height(44), s.Radius(8))
				} else {
					ui.Image(assets.LoaderIcon(a.Detail.Peek().Loader)).Style(s.Width(44), s.Height(44), s.Radius(8))
				}
			})
			ui.ButtonBase().Label("Upload icon").Style(smallBtn).Disabled(func() bool {
				return a.Detail.Get().IconBusy
			}).OnClick(func() { pickIcon(a) }).Children(func() {
				ui.Icon(assets.Icon("upload")).Style(s.Width(13), s.Height(13))
				ui.Text("Upload")
			})
			ui.ButtonBase().Label("Clear icon").Style(smallGhost).Disabled(func() bool {
				return a.Detail.Get().IconBusy
			}).OnClick(func() { a.ClearIcon(a.Detail.Peek().ID) }).Children(func() {
				ui.Text("Clear")
			})
		})
	})
}

func pickIcon(a *appmodel.App) {
	go func() {
		paths, err := mygoDialogOpen()
		if err != nil || len(paths) == 0 {
			return
		}
		id := a.Detail.Peek().ID
		a.PostUI(func() { a.SetIconFromFile(id, paths[0]) })
	}()
}

func settingsSection(a *appmodel.App) {
	draftField := func(label, key string) {
		ui.Column().Style(fieldStack).Children(func() {
			ui.Text(label).Style(fieldLabel)
			sig := ui.NewSignal(draftValue(a.Detail.Peek().Draft, key))
			ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
				a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { setDraftValue(d, key, v) })
			})
			ui.Watch(func() string { return draftValue(a.Detail.Get().Draft, key) }, func(v string, _ string) {
				if sig.Peek() != v {
					sig.Set(v)
				}
			})
			el := ui.TextInputBase(sig)
			el.Element.Style(s.Width(s.Fill), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			el.Label(label).Placeholder("Default")
			el.OnSubmit(func() {
				st := a.Detail.Peek()
				if appmodel.DetailDirty(st) && st.Busy == "" {
					a.SaveDetail()
				}
			})
		})
	}
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Text("Performance").Style(sectionTitle)
		ui.Row().Style(s.Gap(12)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField("Min RAM (MB)", "minRamMB") })
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField("Max RAM (MB)", "maxRamMB") })
		})
	})
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Text("Display").Style(sectionTitle)
		ui.Row().Style(s.Gap(12)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField("Width", "resolutionW") })
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField("Height", "resolutionH") })
		})
		ui.Row().Style(s.Gap(12)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() {
				ui.Column().Style(fieldStack).Children(func() {
					ui.Text("Window mode").Style(fieldLabel)
					draftSelect(a, "windowMode", []string{"", "Windowed", "Fullscreen", "Borderless"}, func(v string) string {
						if v == "" {
							return "Default"
						}
						return v
					})
				})
			})
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() {
				ui.Column().Style(fieldStack).Children(func() {
					ui.Text("GPU").Style(fieldLabel)
					draftSelect(a, "gpuPreference", []string{"", "auto", "discrete", "integrated"}, func(v string) string {
						if v == "" {
							return "Default"
						}
						return strings.ToUpper(v[:1]) + v[1:]
					})
				})
			})
		})
	})
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Text("Launch").Style(sectionTitle)
		draftField("JVM arguments", "jvmArgs")
		draftField("Wrapper command", "wrapperCommand")
		draftField("Java path", "javaPath")
		ui.Show(func() bool { return a.Detail.Get().RequiredJava > 0 }, func() {
			ui.Text(func() string {
				return "Minecraft " + a.Detail.Get().MCVersion + " needs Java " + itoa(a.Detail.Get().RequiredJava) + " or newer."
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func draftSelect(a *appmodel.App, key string, choices []string, label func(string) string) {
	sig := ui.NewSignal(draftValue(a.Detail.Peek().Draft, key))
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
		a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { setDraftValue(d, key, v) })
	})
	ui.Watch(func() string { return draftValue(a.Detail.Get().Draft, key) }, func(v string, _ string) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	parts := ui.SelectBase(sig)
	parts.Trigger.Label(key).Style(selectTr).Children(func() {
		ui.Text(func() string { return label(sig.Get()) })
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel)
		for _, c := range choices {
			parts.Item(c).Label(label(c)).Style(popupItem).Children(func() { ui.Text(label(c)) })
		}
	})
}

func detailFoot(a *appmodel.App) {
	ui.Row().Style(sheetFoot).Children(func() {
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label("Open folder").Style(smallBtn).OnClick(func() {
				a.OpenInstanceFolder(a.Detail.Peek().ID)
			}).Children(func() {
				ui.Icon(assets.Icon("folder-open")).Style(s.Width(13), s.Height(13))
				ui.Text("Open folder")
			})
			ui.ButtonBase().Label("Delete instance").Style(dangerBtn).OnClick(func() {
				d := a.Detail.Peek()
				a.CloseDetail()
				a.RequestDelete(d.ID, d.Name)
			}).Children(func() {
				ui.Text("Delete")
			})
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return appmodel.DetailDirty(a.Detail.Get()) }, func() {
				ui.Text(func() string {
					return itoa(dirtyCount(a.Detail.Peek())) + " unsaved"
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.ButtonBase().Label("Revert changes").Style(smallGhost).Disabled(func() bool {
				d := a.Detail.Get()
				return !appmodel.DetailDirty(d) || d.Busy != ""
			}).OnClick(func() {
				a.Detail.Update(func(d appmodel.DetailState) appmodel.DetailState { d.Draft = d.Saved; return d })
			}).Children(func() {
				ui.Text("Revert")
			})
			ui.ButtonBase().Label("Save settings").Style(primaryBtn).Disabled(func() bool {
				d := a.Detail.Get()
				return !appmodel.DetailDirty(d) || d.Busy != ""
			}).OnClick(func() { a.SaveDetail() }).Children(func() {
				ui.Text(func() string {
					if a.Detail.Get().Busy == "save" {
						return "Saving..."
					}
					return "Save"
				})
			})
		})
	})
}

func dirtyCount(d appmodel.DetailState) int {
	n := 0
	if d.Draft.MinRamMB != d.Saved.MinRamMB {
		n++
	}
	if d.Draft.MaxRamMB != d.Saved.MaxRamMB {
		n++
	}
	if d.Draft.ResolutionW != d.Saved.ResolutionW {
		n++
	}
	if d.Draft.ResolutionH != d.Saved.ResolutionH {
		n++
	}
	if d.Draft.JavaPath != d.Saved.JavaPath {
		n++
	}
	if d.Draft.JVMArgs != d.Saved.JVMArgs {
		n++
	}
	if d.Draft.WindowMode != d.Saved.WindowMode {
		n++
	}
	if d.Draft.GPUPreference != d.Saved.GPUPreference {
		n++
	}
	if d.Draft.WrapperCommand != d.Saved.WrapperCommand {
		n++
	}
	return n
}
