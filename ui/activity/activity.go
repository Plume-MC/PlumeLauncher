// Package activity is the floating activity panel (Fase 5): download and
// launch status, virtualized console log, and Java downloads tab.
package activity

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel     = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Direction(s.Vertical))
	headerRow = s.Of(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	section   = s.Of(s.Width(s.Fill), s.Padding(10, 16), s.Gap(6), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	mono      = s.Of(s.Font(theme.FontMono), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	titleSt   = s.Of(s.FontSize(13), s.FontWeight(s.Bold))
	labelSt   = s.Of(s.FontSize(12), s.FontWeight(s.Medium))
	dimSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	errSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.Danger))
	tabRow    = s.Of(s.Width(s.Fill), s.Padding(6, 16), s.Gap(4), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	tabBtn    = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(12), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	tabOn     = s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text))
	tabOff    = s.Of(s.TextColor(s.Palette.TextMuted))
	iconBtn   = s.Of(s.Width(26), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	smallBtn  = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium), s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.Danger.Alpha(0.8))))
	logRow    = s.Of(s.Font(theme.FontMono), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(1, 12))
)

// View renders the panel body; the shell places it as an overlay when
// open (RULES B-10: no new window).
func View(a *appmodel.App) {
	act := a.Activity
	ui.Column().Style(panel).Children(func() {
		ui.Row().Style(headerRow).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("terminal-2")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				ui.Text("Activity").Style(titleSt)
			})
			ui.ButtonBase().Label("Close activity panel").Style(iconBtn).OnClick(func() {
				a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = false })
			}).Children(func() {
				ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
			})
		})
		downloadSection(a)
		launchSection(a)
		ui.Row().Style(tabRow).Children(func() {
			ui.ButtonBase().Label("Console").Style(tabBtn, s.Dynamic(func() s.Attr {
				if act.Get().Tab == 0 {
					return tabOn
				}
				return tabOff
			})).OnClick(func() { a.SetActivity(func(v *appmodel.Activity) { v.Tab = 0 }) }).Children(func() {
				ui.Text("Console")
			})
			ui.ButtonBase().Label("Java").Style(tabBtn, s.Dynamic(func() s.Attr {
				if act.Get().Tab == 1 {
					return tabOn
				}
				return tabOff
			})).OnClick(func() { a.SetActivity(func(v *appmodel.Activity) { v.Tab = 1 }) }).Children(func() {
				ui.Text("Java")
			})
			ui.Spacer()
			ui.ButtonBase().Label("Copy console").Style(iconBtn).OnClick(func() { copyLogs(a) }).Children(func() {
				ui.Icon(assets.Icon("copy")).Style(s.Width(14), s.Height(14))
			})
			ui.ButtonBase().Label("Clear console").Style(iconBtn).Disabled(func() bool {
				return len(a.Store.Peek().Logs) == 0
			}).OnClick(func() {
				a.Store.Update(func(m *appmodel.Model) { m.Logs = nil })
			}).Children(func() {
				ui.Icon(assets.Icon("trash")).Style(s.Width(14), s.Height(14))
			})
		})
		ui.Show(func() bool { return act.Get().Tab == 0 }, func() { consoleBody(a) }, func() { javaBody(a) })
	})
}

func downloadSection(a *appmodel.App) {
	ui.Show(func() bool {
		d := a.Activity.Get().Download
		return d != nil && (d.Status == "downloading" || d.Status == "repairing" || d.Status == "failed")
	}, func() {
		ui.Column().Style(section).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					d := a.Activity.Get().Download
					if d == nil {
						return ""
					}
					switch d.Status {
					case "repairing":
						return "Repairing files"
					case "failed":
						return "Install failed"
					}
					return "Installing files"
				}).Style(labelSt)
				ui.Show(func() bool {
					d := a.Activity.Get().Download
					return d != nil && (d.Status == "downloading" || d.Status == "repairing")
				}, func() {
					ui.ButtonBase().Label("Cancel download").Style(smallBtn).OnClick(func() {
						if d := a.Activity.Peek().Download; d != nil {
							a.RunAction(d.InstanceID, appmodel.ActionCancel, postFor(), toastFor())
						}
					}).Children(func() {
						ui.Text("Cancel")
					})
				})
			})
			ui.ProgressBar(func() float64 {
				d := a.Activity.Get().Download
				if d == nil {
					return 0
				}
				if d.TotalBytes > 0 {
					return float64(d.ByteProgress) / float64(d.TotalBytes)
				}
				if d.TotalFiles > 0 {
					return float64(d.FileProgress) / float64(d.TotalFiles)
				}
				return 0
			}).Label("Download progress")
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Text(func() string {
					d := a.Activity.Get().Download
					if d == nil {
						return ""
					}
					return fmt.Sprintf("%d/%d files", d.FileProgress, d.TotalFiles)
				}).Style(dimSt)
				ui.Show(func() bool {
					d := a.Activity.Get().Download
					return d != nil && d.TotalBytes > 0
				}, func() {
					ui.Text(func() string {
						d := a.Activity.Get().Download
						if d == nil {
							return ""
						}
						return fmt.Sprintf("%d MB / %d MB", d.ByteProgress/1024/1024, d.TotalBytes/1024/1024)
					}).Style(dimSt)
				})
				ui.Show(func() bool {
					d := a.Activity.Get().Download
					return d != nil && d.Speed > 0
				}, func() {
					ui.Text(func() string {
						d := a.Activity.Get().Download
						if d == nil {
							return ""
						}
						return fmt.Sprintf("%d KB/s", int(d.Speed/1024))
					}).Style(dimSt)
				})
			})
			ui.Show(func() bool {
				d := a.Activity.Get().Download
				return d != nil && d.Error != ""
			}, func() {
				ui.Text(func() string {
					d := a.Activity.Get().Download
					if d == nil {
						return ""
					}
					return d.Error
				}).Style(errSt)
			})
		})
	})
}

func launchSection(a *appmodel.App) {
	ui.Show(func() bool {
		l := a.Activity.Get().Launch
		return l != nil && (l.State == "preparing" || l.State == "running" || l.State == "stopping" || l.State == "failed" || l.State == "crashed")
	}, func() {
		ui.Column().Style(section).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					l := a.Activity.Get().Launch
					if l == nil {
						return ""
					}
					switch l.State {
					case "preparing":
						return "Preparing Minecraft"
					case "running":
						return "Minecraft is running"
					case "stopping":
						return "Stopping Minecraft"
					case "crashed":
						return "Minecraft crashed"
					}
					return "Launch failed"
				}).Style(labelSt)
				ui.Show(func() bool {
					l := a.Activity.Get().Launch
					return l != nil && l.State == "running"
				}, func() {
					ui.ButtonBase().Label("Stop Minecraft").Style(smallBtn).OnClick(func() {
						if l := a.Activity.Peek().Launch; l != nil {
							a.RunAction(l.InstanceID, appmodel.ActionStop, postFor(), toastFor())
						}
					}).Children(func() {
						ui.Text("Stop")
					})
				})
			})
			ui.Show(func() bool {
				l := a.Activity.Get().Launch
				return l != nil && l.ExitCode != nil
			}, func() {
				ui.Text(func() string {
					l := a.Activity.Get().Launch
					if l == nil || l.ExitCode == nil {
						return ""
					}
					return fmt.Sprintf("Exit code %d", *l.ExitCode)
				}).Style(s.Of(s.Font(theme.FontMono), s.FontSize(11), s.TextColor(s.Palette.Danger)))
			})
			ui.Show(func() bool {
				l := a.Activity.Get().Launch
				return l != nil && l.Error != ""
			}, func() {
				ui.Text(func() string {
					l := a.Activity.Get().Launch
					if l == nil {
						return ""
					}
					return l.Error
				}).Style(errSt)
			})
		})
	})
}

func consoleBody(a *appmodel.App) {
	logs := a.LogsMemo()
	ui.Box().Style(s.Grow(1), s.Height(0), s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return len(logs.Get()) == 0 }, func() {
			ui.Text("No console output.").Style(s.Padding(12), dimSt)
		}, func() {
			ui.List(logs, func(l appmodel.LogLine) int { return l.ID }, func(l appmodel.LogLine, _ ui.ListRow) {
				ui.Text(l.Message).Style(s.Of(logRow, logTone(l.Level)))
			}).Label("Console output").Style(s.Grow(1), s.Height(0)).EstimatedRowHeight(18)
		})
	})
}

func javaBody(a *appmodel.App) {
	ui.Box().Style(s.Grow(1), s.Height(0), s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return a.Store.Peek().JavaProgress == nil }, func() {
			ui.Text("No JDK downloads.").Style(s.Padding(12), dimSt)
		}, func() {
			ui.Column().Style(s.Padding(12), s.Gap(4)).Children(func() {
				ui.Text(func() string {
					jp := a.Store.Get().JavaProgress
					if jp == nil {
						return ""
					}
					return fmt.Sprintf("Java %d", jp.Major)
				}).Style(labelSt)
				ui.Text(func() string {
					jp := a.Store.Get().JavaProgress
					if jp == nil || jp.Status == "" {
						return ""
					}
					return strings.ToUpper(jp.Status[:1]) + jp.Status[1:]
				}).Style(dimSt)
				ui.Show(func() bool {
					jp := a.Store.Get().JavaProgress
					return jp != nil && jp.TotalBytes > 0
				}, func() {
					ui.ProgressBar(func() float64 {
						jp := a.Store.Get().JavaProgress
						if jp == nil || jp.TotalBytes == 0 {
							return 0
						}
						return float64(jp.BytesRead) / float64(jp.TotalBytes)
					}).Label("Java download progress")
				})
			})
		})
	})
}

func postFor() func(func()) {
	return func(fn func()) {
		if c := ui.Current(); c != nil {
			c.Post(fn)
			return
		}
		fn()
	}
}

func toastFor() appmodel.ToastSink {
	return func(msg string, isErr bool) {
		if c := ui.Current(); c != nil {
			if isErr {
				c.AddToast(ui.Toast{Title: msg, Type: "error", Timeout: 6e9})
			} else {
				c.Toast(msg)
			}
		}
	}
}

func logTone(level string) s.Attr {
	switch level {
	case "error":
		return s.TextColor(s.Palette.Danger)
	case "warn", "warning":
		return s.TextColor(s.Palette.Warning)
	}
	return s.TextColor(s.Palette.TextMuted)
}

func copyLogs(a *appmodel.App) {
	var b strings.Builder
	for _, l := range a.Store.Peek().Logs {
		b.WriteString(l.Message)
		b.WriteByte('\n')
	}
	if c := ui.Current(); c != nil {
		c.WriteClipboard(b.String())
		c.Toast("Console copied")
	}
}
