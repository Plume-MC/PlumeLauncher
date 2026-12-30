package library

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	transferPanel = s.Of(s.Width(620), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(90)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	transferHead  = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(16, 20, 8, 20))
	transferBody  = s.Of(s.Width(s.Fill), s.Padding(8, 20), s.Gap(12), s.Overflow(s.Scroll))
	transferFoot  = s.Of(s.Width(s.Fill), s.Padding(12, 20, 16, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	infoCard      = s.Of(s.Width(s.Fill), s.Padding(12), s.Gap(6), s.Radius(10), s.Background(theme.MetaStrip))
	infoLine      = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	infoValue     = s.Of(s.FontSize(13), s.FontWeight(s.Medium))
	divider       = s.Of(s.Width(s.Fill), s.Height(1), s.Background(theme.MetaStrip))
)

func formatTransferBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
}

func transferLoaderLabel(loader string) string {
	if loader == "" || loader == "vanilla" {
		return "Vanilla"
	}
	return loaderLabel(loader)
}

func transferFormatLabel(format string) string {
	switch format {
	case content.ExportFormatPlume:
		return "Plume archive"
	case content.ExportFormatMRPack:
		return ".mrpack"
	case content.ExportFormatPrism:
		return "Prism / MultiMC"
	}
	return format
}

func pickImportFile(a *appmodel.App) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   "Pick import archive",
			Filters: []mygo.FileFilter{{Name: "Archives", Extensions: []string{"zip", "mrpack"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.PostUI(func() { a.PreviewImportSource(paths[0]) })
	}()
}

func pickImportFolder(a *appmodel.App) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "Pick Prism or MultiMC instance folder",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.PostUI(func() { a.PreviewImportSource(paths[0]) })
	}()
}

// ImportDialog imports a .mrpack, Plume archive, or Prism/MultiMC source
// as a new instance after showing its validation result.
func ImportDialog(a *appmodel.App) {
	if a.Import == nil || a.ImportOpen == nil {
		return
	}
	primitives.Modal(a.ImportOpen, transferPanel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
			ui.Row().Style(transferHead).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Import instance").Style(s.FontSize(20), s.FontWeight(s.Bold))
					ui.Text("Create a new instance from a .mrpack, Plume archive, or Prism/MultiMC instance.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
				primitives.IconButton("Close import dialog", func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
				}).Style(ghostSize).OnClick(func() { a.CloseImport() })
			})
			ui.ScrollView().Style(transferBody).Children(func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Show(func() bool {
						return a.ImportJob != nil && a.ImportJob.Get().Active
					}, func() {
						importActiveSection(a)
					}, func() {
						importSourceRow(a)
						importPreviewBody(a)
					})
				})
			})
			importFooter(a)
		})
	})
}

func importActiveSection(a *appmodel.App) {
	ui.Column().Style(infoCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Text(func() string {
				j := a.ImportJob.Get()
				return "Importing " + transferFormatLabel(j.Format)
			}).Style(infoValue)
			ui.Text(func() string {
				j := a.ImportJob.Get()
				if j.Total > 0 {
					return fmt.Sprintf("%s / %s", formatTransferBytes(j.Done), formatTransferBytes(j.Total))
				}
				return ""
			}).Style(infoLine)
		})
		ui.Text(func() string {
			j := a.ImportJob.Get()
			line := j.SourcePath
			if line == "" {
				line = j.SourceName
			}
			if j.InstanceName != "" {
				line += " → " + j.InstanceName
			}
			return line
		}).Style(infoLine, s.MaxLines(2))
		ui.ProgressBar(func() float64 {
			j := a.ImportJob.Get()
			if j.Total > 0 {
				return float64(j.Done) / float64(j.Total)
			}
			return 0
		}).Label("Import progress").Style(s.Height(8), s.Radius(4))
		ui.Text("You can close this dialog; the import keeps running in Activity → Downloads.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}

func importSourceRow(a *appmodel.App) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("Source").Style(fieldLabel)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					st := a.Import.Get()
					if st.SourcePath == "" {
						return "No file or folder selected"
					}
					return st.SourcePath
				}).Style(s.FontSize(13), s.MaxLines(1))
			})
			primitives.Button("Pick file", primitives.ButtonSoft).Style(ghostSize).Disabled(func() bool {
				return a.Import.Get().Busy || a.Import.Get().Previewing
			}).OnClick(func() { pickImportFile(a) })
			primitives.Button("Pick folder", primitives.ButtonSoft).Style(ghostSize).Disabled(func() bool {
				return a.Import.Get().Busy || a.Import.Get().Previewing
			}).OnClick(func() { pickImportFolder(a) })
		})
	})
}

func importPreviewBody(a *appmodel.App) {
	ui.Show(func() bool { return a.Import.Get().Previewing }, func() {
		ui.Text("Checking source...").Style(infoLine)
	})
	ui.Show(func() bool { return a.Import.Get().PreviewErr != "" }, func() {
		ui.Column().Style(infoCard).Children(func() {
			ui.Text("This source cannot be imported").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
			ui.Text(func() string { return a.Import.Get().PreviewErr }).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
	})
	ui.Show(func() bool { return a.Import.Get().HasPreview }, func() {
		st := a.Import.Peek()
		ui.Column().Style(infoCard).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(transferFormatLabel(st.Preview.Format)).Style(infoValue)
				ui.Text(func() string {
					p := a.Import.Get().Preview
					return fmt.Sprintf("%d files · %s", p.FileCount, formatTransferBytes(p.TotalBytes))
				}).Style(infoLine)
			})
			ui.Text(func() string {
				p := a.Import.Get().Preview
				return "Minecraft " + p.MCVersion + " · " + transferLoaderLabel(p.Loader)
			}).Style(infoLine)
			ui.Show(func() bool { return a.Import.Get().Preview.LoaderVersion != "" }, func() {
				ui.Text(func() string { return "Loader version " + a.Import.Get().Preview.LoaderVersion }).Style(infoLine)
			})
		})
		name := ui.NewSignal(a.Import.Peek().Name)
		ui.Watch(func() string { return name.Get() }, func(v string, _ string) { a.SetImportName(v) })
		ui.Watch(func() string { return a.Import.Get().Name }, func(v string, _ string) {
			if name.Peek() != v {
				name.Set(v)
			}
		})
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text("Instance name").Style(fieldLabel)
			el := primitives.Input(name)
			el.Element.Style(fieldInput)
			el.MaxLength(48)
			el.Label("Instance name")
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			primitives.ToggleChip("Include worlds", func() bool { return a.Import.Get().IncludeWorlds }, func() {
				a.SetImportIncludeWorlds(!a.Import.Peek().IncludeWorlds)
			})
			ui.Text("Worlds travel only when this is on and the source contains them.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})
	ui.Show(func() bool { return importErrorText(a) != "" }, func() {
		ui.Text(func() string { return importErrorText(a) }).Style(errText)
	})
}

func importErrorText(a *appmodel.App) string {
	if a.ImportJob != nil && a.ImportJob.Get().Error != "" {
		return a.ImportJob.Get().Error
	}
	return a.Import.Get().Error
}

func importFooter(a *appmodel.App) {
	ui.Row().Style(transferFoot).Children(func() {
		ui.Text(func() string {
			if a.ImportJob != nil && a.ImportJob.Get().Active {
				return "Closing this dialog keeps the import running in Activity → Downloads."
			}
			st := a.Import.Get()
			if st.HasPreview {
				return "A new instance is created; existing instances are never overwritten."
			}
			return "Pick a source to validate it before importing."
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			primitives.Button("Close", primitives.ButtonGhost).Style(createG).OnClick(func() { a.CloseImport() })
			ui.Show(func() bool { return a.ImportJob != nil && a.ImportJob.Get().Active }, func() {
				primitives.Button("Cancel import", primitives.ButtonDanger).Style(createP).OnClick(func() { a.CancelImport() })
			}, func() {
				primitives.Button("Import", primitives.ButtonPrimary).Style(createP).Disabled(func() bool {
					st := a.Import.Get()
					return st.Busy || !st.HasPreview || strings.TrimSpace(st.SourcePath) == ""
				}).OnClick(func() {
					if a.Import.Peek().HasPreview && !a.Import.Peek().Busy {
						a.SubmitImport()
					}
				})
			})
		})
	})
}

func pickExportDestination(a *appmodel.App) {
	st := a.Export.Peek()
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "Save export",
			DefaultPath: st.Destination,
		})
		if err != nil || path == "" {
			return
		}
		a.PostUI(func() { a.SetExportDestination(path) })
	}()
}

var exportFormats = []struct {
	id, label string
}{
	{content.ExportFormatPlume, "Plume archive"},
	{content.ExportFormatMRPack, "Modrinth .mrpack"},
	{content.ExportFormatPrism, "Prism / MultiMC"},
}

// ExportDialog writes the instance shown in detail to a portable archive
// after the user picks a format and destination.
func ExportDialog(a *appmodel.App) {
	if a.Export == nil || a.ExportOpen == nil {
		return
	}
	primitives.Modal(a.ExportOpen, transferPanel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
			ui.Row().Style(transferHead).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Export instance").Style(s.FontSize(20), s.FontWeight(s.Bold))
					ui.Text(func() string { return a.Export.Get().InstanceName }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
				primitives.IconButton("Close export dialog", func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
				}).Style(ghostSize).Disabled(func() bool { return a.Export.Get().Busy }).OnClick(func() { a.CloseExport() })
			})
			ui.ScrollView().Style(transferBody).Children(func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text("Format").Style(fieldLabel)
						ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
							for _, f := range exportFormats {
								format := f
								primitives.SegmentButton(format.label, func() bool {
									return a.Export.Get().Format == format.id
								}, func() { a.SetExportFormat(format.id) })
							}
						})
					})
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text("Save to").Style(fieldLabel)
						dest := ui.NewSignal(a.Export.Peek().Destination)
						ui.Watch(func() string { return dest.Get() }, func(v string, _ string) { a.SetExportDestination(v) })
						ui.Watch(func() string { return a.Export.Get().Destination }, func(v string, _ string) {
							if dest.Peek() != v {
								dest.Set(v)
							}
						})
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								el := primitives.Input(dest)
								el.Element.Style(fieldInput)
								el.Label("Export destination")
							})
							primitives.Button("Choose...", primitives.ButtonSoft).Style(ghostSize).Disabled(func() bool {
								return a.Export.Get().Busy
							}).OnClick(func() { pickExportDestination(a) })
						})
					})
					ui.Show(func() bool { return a.Export.Get().Format != content.ExportFormatMRPack }, func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							primitives.ToggleChip("Include worlds", func() bool { return a.Export.Get().IncludeWorlds }, func() {
								a.SetExportIncludeWorlds(!a.Export.Peek().IncludeWorlds)
							})
							ui.Text("Worlds and saves are copied only when this is on.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
					})
					ui.Show(func() bool { return a.Export.Get().Format == content.ExportFormatMRPack }, func() {
						ui.Text("Worlds, screenshots, and logs are never included in .mrpack exports.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					})
					ui.Text(func() string {
						switch a.Export.Get().Format {
						case content.ExportFormatMRPack:
							return "Mods tracked from Modrinth keep download links; other content and configs travel in overrides."
						case content.ExportFormatPrism:
							return "Writes instance.cfg, mmc-pack.json, and the selected .minecraft content."
						default:
							return "Writes a versioned Plume manifest with the selected content; vanilla game files are not bundled."
						}
					}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					ui.Show(func() bool { return a.Export.Get().Error != "" }, func() {
						ui.Text(func() string { return a.Export.Get().Error }).Style(errText)
					})
					ui.Show(func() bool { return a.Export.Get().Result != "" }, func() {
						ui.Text(func() string { return "Exported to " + a.Export.Get().Result }).Style(s.FontSize(13), s.TextColor(s.Palette.Success))
					})
					ui.Show(func() bool { return a.Export.Get().Busy }, func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
							ui.Text(func() string {
								st := a.Export.Get()
								if st.Total > 0 {
									return fmt.Sprintf("Exporting... %s / %s", formatTransferBytes(st.Done), formatTransferBytes(st.Total))
								}
								return "Exporting..."
							}).Style(infoLine)
							primitives.Button("Cancel", primitives.ButtonSoft).Style(ghostSize).OnClick(func() { a.CancelTransfer() })
						})
					})
				})
			})
			ui.Row().Style(transferFoot).Children(func() {
				ui.Text(func() string {
					if a.Export.Get().Busy {
						return "Keep the launcher open while the archive is written."
					}
					return "No account tokens, logs, or screenshots are exported."
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					primitives.Button("Close", primitives.ButtonGhost).Style(createG).Disabled(func() bool {
						return a.Export.Get().Busy
					}).OnClick(func() { a.CloseExport() })
					primitives.ButtonContent("Export", primitives.ButtonPrimary, func() {
						ui.Text(func() string {
							if a.Export.Get().Busy {
								return "Exporting..."
							}
							return "Export"
						})
					}).Style(createP).Disabled(func() bool {
						st := a.Export.Get()
						return st.Busy || st.InstanceID == "" || strings.TrimSpace(st.Destination) == ""
					}).OnClick(func() {
						if st := a.Export.Peek(); !st.Busy && st.InstanceID != "" {
							a.SubmitExport()
						}
					})
				})
			})
		})
	})
}
