// Package activity is the floating activity panel: download and launch
// status, JDK downloads, and the virtualized console log.
package activity

import (
	"fmt"
	"sort"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel     = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Card), s.Direction(s.Vertical))
	headerRow = s.Of(s.Width(s.Fill), s.Padding(14, 18), s.Align(s.Center), s.Justify(s.SpaceBetween))
	titleSt   = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	iconSize  = s.Of(s.Width(38), s.Height(38), s.Radius(10))
	tabRow    = s.Of(s.Width(s.Fill), s.Padding(2, 18, 12, 18), s.Gap(8), s.Align(s.Center))
	tabGroup  = s.Of(s.Gap(4), s.Padding(4), s.Radius(12), s.Background(theme.MetaStrip))
	tabSize   = s.Of(s.Height(36), s.Gap(6))
	tabCount  = s.Of(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(theme.AccentForeground))
	body      = s.Of(s.Grow(1), s.Height(0), s.Width(s.Fill), s.Padding(0, 16, 16, 16))
	card      = s.Of(s.Width(s.Fill), s.Padding(14, 16), s.Gap(10), s.Radius(14), s.Background(theme.MetaStrip))
	cardTitle = s.Of(s.FontSize(15), s.FontWeight(s.Semibold))
	labelSt   = s.Of(s.FontSize(13), s.FontWeight(s.Medium))
	dimSt     = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	monoSt    = s.Of(s.Font(theme.FontMono), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	errSt     = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	actSize   = s.Of(s.Height(36), s.Padding(6, 12), s.Radius(9), s.FontSize(13), s.Gap(6))
	logBox    = s.Of(s.Grow(1), s.Height(0), s.Width(s.Fill), s.Radius(12), s.Background(theme.MetaStrip))
	logRow    = s.Of(s.Font(theme.FontMono), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(2, 12))
	emptyBox  = s.Of(s.Grow(1), s.Height(0), s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))
)

// View renders the panel body; the shell places it as an overlay when
// open (RULES B-10: no new window).
func View(a *appmodel.App) {
	act := a.Activity
	ui.Column().Style(panel).Children(func() {
		ui.Row().Style(headerRow).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("terminal-2")).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
				ui.Text("Activity").Style(titleSt)
			})
			primitives.IconButton("Close activity panel", func() {
				ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
			}).Style(iconSize).OnClick(func() { a.CloseActivityPanel() })
		})
		ui.Row().Style(tabRow).Children(func() {
			ui.Row().Style(tabGroup).Children(func() {
				tabButton(a, act, "Console", 0)
				tabButton(a, act, "Downloads", 1)
			})
			ui.Spacer()
			ui.Show(func() bool { return act.Get().Tab == 0 }, func() {
				primitives.IconButton("Copy console", func() {
					ui.Icon(assets.Icon("copy")).Style(s.Width(16), s.Height(16))
				}).Style(iconSize).OnClick(func() { copyLogs(a) })
				primitives.IconButton("Clear console", func() {
					ui.Icon(assets.Icon("trash")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				}).Style(iconSize).Disabled(func() bool {
					return len(a.Store.Get().Logs) == 0
				}).OnClick(func() { a.ClearLogs() })
			})
		})
		ui.Box().Style(body).Children(func() {
			ui.Show(func() bool { return act.Get().Tab == 0 }, func() { consoleBody(a) }, func() { downloadsBody(a) })
		})
	})
}

func tabButton(a *appmodel.App, act *ui.Signal[appmodel.Activity], label string, tab int) {
	primitives.SegmentContent(label, func() bool { return act.Get().Tab == tab }, func() {
		a.SetActivity(func(v *appmodel.Activity) { v.Tab = tab })
	}, func() {
		ui.Text(label)
		if tab == 1 {
			ui.Show(func() bool { return a.ActivityCount() > 0 }, func() {
				ui.Text(func() string { return itoa(a.ActivityCount()) }).Style(tabCount)
			})
		}
	}).Style(tabSize)
}

func downloadsBody(a *appmodel.App) {
	ui.DynamicOn(func() string { return downloadCardsKey(a) }, func(key string) {
		if key == "" {
			ui.Column().Style(emptyBox).Children(func() {
				ui.Icon(assets.Icon("download")).Style(s.Width(32), s.Height(32), s.TextColor(s.Palette.TextMuted))
				ui.Text("Nothing downloading right now.").Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text("Installs, repairs, and Java downloads show up here.").Style(dimSt, s.TextAlign(s.Center))
			})
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Show(func() bool { return a.PackInstall != nil && a.PackInstall.Get().Active }, func() {
					packInstallCard(a)
				})
				ui.Show(func() bool {
					return a.ImportJob != nil && (a.ImportJob.Get().Active || a.ImportJob.Get().Error != "")
				}, func() { importJobCard(a) })
				ui.Show(func() bool {
					d := a.Activity.Get().Download
					return d != nil && visibleDownload(d.Status)
				}, func() { downloadCard(a) })
				ui.Show(func() bool {
					l := a.Activity.Get().Launch
					return l != nil && visibleLaunch(l.State)
				}, func() { launchCard(a) })
				javaCards(a)
			})
		})
	})
}

func downloadCardsKey(a *appmodel.App) string {
	sig := ""
	if a.PackInstall != nil && a.PackInstall.Get().Active {
		sig += "p:modpack;"
	}
	if a.ImportJob != nil && a.ImportJob.Get().Active {
		sig += "i:active;"
	} else if a.ImportJob != nil && a.ImportJob.Get().Error != "" {
		sig += "i:error;"
	}
	if d := a.Activity.Get().Download; d != nil && visibleDownload(d.Status) {
		sig += "d:" + d.InstanceID + ":" + d.Status + ";"
	}
	if l := a.Activity.Get().Launch; l != nil && visibleLaunch(l.State) {
		sig += "l:" + l.InstanceID + ":" + l.State + ";"
	}
	m := a.Store.Get()
	for _, major := range sortedJavaMajors(m.JavaDownloads) {
		jp := m.JavaDownloads[major]
		if visibleJava(jp.Status) {
			sig += fmt.Sprintf("j:%d:%s;", major, jp.Status)
		}
	}
	return sig
}

// instanceLabel returns "name · MCVersion" for an instance id, or a short
// fallback when the list has not loaded the instance.
func instanceLabel(a *appmodel.App, id string) string {
	for _, inst := range a.Store.Get().Instances {
		if inst.ID == id {
			if inst.MCVersion != "" {
				return inst.Name + " · " + inst.MCVersion
			}
			return inst.Name
		}
	}
	if id == "" {
		return ""
	}
	return id
}

func visibleDownload(status string) bool {
	return status == "downloading" || status == "repairing" || status == "verifying" || status == "failed"
}

func visibleLaunch(state string) bool {
	return state == "preparing" || state == "running" || state == "stopping" || state == "failed" || state == "crashed"
}

func visibleJava(status string) bool {
	switch status {
	case "downloading", "paused", "verifying", "extracting", "completed", "failed":
		return true
	}
	return false
}

func activeJava(status string) bool {
	return status == "downloading" || status == "verifying" || status == "extracting"
}

func downloadCard(a *appmodel.App) {
	dOf := func() *services.DownloadProgressEvent { return a.Activity.Get().Download }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					d := dOf()
					if d == nil {
						return ""
					}
					switch d.Status {
					case "repairing":
						return "Repairing files"
					case "verifying":
						return "Finalizing install"
					case "failed":
						return "Install failed"
					}
					return "Installing files"
				}).Style(cardTitle)
				ui.Show(func() bool {
					d := dOf()
					return d != nil && d.InstanceID != ""
				}, func() {
					ui.Text(func() string {
						d := dOf()
						if d == nil {
							return ""
						}
						return instanceLabel(a, d.InstanceID)
					}).Style(dimSt, s.MaxLines(1))
				})
			})
			ui.Show(func() bool {
				d := dOf()
				return d != nil && (d.Status == "downloading" || d.Status == "repairing")
			}, func() {
				primitives.Button("Cancel download", primitives.ButtonDanger).Style(actSize).OnClick(func() {
					if d := dOf(); d != nil {
						runAction(a, d.InstanceID, appmodel.ActionCancel)
					}
				})
			})
		})
		ui.ProgressBar(func() float64 {
			d := dOf()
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
		}).Label("Download progress").Style(s.Height(8), s.Radius(4))
		ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
			ui.Text(func() string {
				d := dOf()
				if d == nil {
					return ""
				}
				return fmt.Sprintf("%d/%d files", d.FileProgress, d.TotalFiles)
			}).Style(monoSt)
			ui.Show(func() bool {
				d := dOf()
				return d != nil && d.TotalBytes > 0
			}, func() {
				ui.Text(func() string {
					d := dOf()
					if d == nil {
						return ""
					}
					return fmt.Sprintf("%d MB / %d MB", d.ByteProgress/1024/1024, d.TotalBytes/1024/1024)
				}).Style(monoSt)
			})
			ui.Show(func() bool {
				d := dOf()
				return d != nil && d.Speed > 0
			}, func() {
				ui.Text(func() string {
					d := dOf()
					if d == nil {
						return ""
					}
					return fmt.Sprintf("%d KB/s", int(d.Speed/1024))
				}).Style(monoSt)
			})
		})
		ui.Show(func() bool {
			d := dOf()
			return d != nil && d.Error != ""
		}, func() {
			ui.Text(func() string {
				d := dOf()
				if d == nil {
					return ""
				}
				return d.Error
			}).Style(errSt)
		})
	})
}

func packInstallCard(a *appmodel.App) {
	pOf := func() appmodel.PackInstallState { return a.PackInstall.Get() }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("Installing modpack").Style(cardTitle)
				ui.Text(func() string {
					p := pOf()
					line := p.PackTitle
					if p.Version != "" {
						line += " · " + p.Version
					}
					if p.InstanceName != "" && p.InstanceName != p.PackTitle {
						line += " → " + p.InstanceName
					}
					return line
				}).Style(dimSt, s.MaxLines(1))
			})
			primitives.Button("Cancel download", primitives.ButtonDanger).Style(actSize).OnClick(func() {
				a.CancelModrinthInstall()
			})
		})
		ui.ProgressBar(func() float64 {
			p := pOf()
			if p.Total > 0 {
				return float64(p.Done) / float64(p.Total)
			}
			return 0
		}).Label("Modpack download progress").Style(s.Height(8), s.Radius(4))
		ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
			ui.Text(func() string {
				p := pOf()
				if p.Total <= 0 {
					return ""
				}
				return fmt.Sprintf("%s / %s", formatPackBytes(p.Done), formatPackBytes(p.Total))
			}).Style(monoSt)
		})
	})
}

func importJobCard(a *appmodel.App) {
	jOf := func() appmodel.ImportJobState { return a.ImportJob.Get() }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					if jOf().Active {
						return "Importing instance"
					}
					return "Import failed"
				}).Style(cardTitle)
				ui.Text(func() string {
					j := jOf()
					line := j.SourceName
					if line == "" {
						line = j.SourcePath
					}
					if j.InstanceName != "" {
						line += " → " + j.InstanceName
					}
					return line
				}).Style(dimSt, s.MaxLines(1))
			})
			ui.Show(func() bool { return jOf().Active }, func() {
				primitives.Button("Cancel import", primitives.ButtonDanger).Style(actSize).OnClick(func() {
					a.CancelImport()
				})
			})
			ui.Show(func() bool { return !jOf().Active && jOf().Error != "" }, func() {
				primitives.Button("Dismiss import error", primitives.ButtonSoft).Style(actSize).OnClick(func() {
					a.ClearImportError()
				})
			})
		})
		ui.Show(func() bool { return jOf().Active }, func() {
			ui.ProgressBar(func() float64 {
				j := jOf()
				if j.Total > 0 {
					return float64(j.Done) / float64(j.Total)
				}
				return 0
			}).Label("Import progress").Style(s.Height(8), s.Radius(4))
			ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
				ui.Text(func() string {
					j := jOf()
					if j.Total <= 0 {
						return ""
					}
					return fmt.Sprintf("%s / %s", formatPackBytes(j.Done), formatPackBytes(j.Total))
				}).Style(monoSt)
			})
		})
		ui.Show(func() bool { return !jOf().Active && jOf().Error != "" }, func() {
			ui.Text(func() string { return jOf().Error }).Style(errSt)
		})
	})
}

func formatPackBytes(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func launchCard(a *appmodel.App) {
	lOf := func() *services.LaunchStateEvent { return a.Activity.Get().Launch }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					l := lOf()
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
				}).Style(cardTitle)
				ui.Show(func() bool {
					l := lOf()
					return l != nil && l.InstanceID != ""
				}, func() {
					ui.Text(func() string {
						l := lOf()
						if l == nil {
							return ""
						}
						return instanceLabel(a, l.InstanceID)
					}).Style(dimSt, s.MaxLines(1))
				})
			})
			ui.Show(func() bool {
				l := lOf()
				return l != nil && l.State == "running"
			}, func() {
				primitives.Button("Stop Minecraft", primitives.ButtonDanger).Style(actSize).OnClick(func() {
					if l := lOf(); l != nil {
						runAction(a, l.InstanceID, appmodel.ActionStop)
					}
				})
			})
		})
		ui.Show(func() bool {
			l := lOf()
			return l != nil && l.ExitCode != nil
		}, func() {
			ui.Text(func() string {
				l := lOf()
				if l == nil || l.ExitCode == nil {
					return ""
				}
				return fmt.Sprintf("Exit code %d", *l.ExitCode)
			}).Style(s.Of(monoSt, s.TextColor(s.Palette.Danger)))
		})
		ui.Show(func() bool {
			l := lOf()
			return l != nil && l.Error != ""
		}, func() {
			ui.Text(func() string {
				l := lOf()
				if l == nil {
					return ""
				}
				return l.Error
			}).Style(errSt)
		})
	})
}

func sortedJavaMajors(m map[int]services.JavaDownloadProgressEvent) []int {
	majors := make([]int, 0, len(m))
	for major := range m {
		majors = append(majors, major)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(majors)))
	return majors
}

func javaCards(a *appmodel.App) {
	m := a.Store.Peek()
	for _, major := range sortedJavaMajors(m.JavaDownloads) {
		if visibleJava(m.JavaDownloads[major].Status) {
			javaCard(a, major)
		}
	}
}

func javaCard(a *appmodel.App, major int) {
	jpOf := func() services.JavaDownloadProgressEvent {
		m := a.Store.Get()
		if m.JavaDownloads == nil {
			return services.JavaDownloadProgressEvent{}
		}
		return m.JavaDownloads[major]
	}
	status := func() string { return jpOf().Status }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("Java " + itoa(major)).Style(cardTitle)
				ui.Text(func() string { return javaStatusLabel(status()) }).Style(dimSt)
			})
			ui.Show(func() bool {
				st := status()
				return activeJava(st) || st == "paused"
			}, func() {
				ui.Text(func() string { return javaPercentText(jpOf()) }).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(theme.AccentForeground))
			})
		})
		ui.Show(func() bool {
			st := status()
			return activeJava(st) || st == "paused"
		}, func() {
			ui.ProgressBar(func() float64 { return javaFraction(jpOf()) }).Label("Java download progress").Style(s.Height(8), s.Radius(4))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10), s.Wrap(true)).Children(func() {
				ui.Text(func() string { return javaBytesText(jpOf()) }).Style(monoSt)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool { return status() == "downloading" }, func() {
						primitives.ButtonContent("Pause Java "+itoa(major), primitives.ButtonDefault, func() {
							ui.Icon(assets.Icon("player-pause")).Style(s.Width(14), s.Height(14))
							ui.Text("Pause")
						}).Style(actSize).OnClick(func() {
							a.PauseJavaDownload(major)
						})
					})
					ui.Show(func() bool { return status() == "paused" }, func() {
						primitives.ButtonContent("Resume Java "+itoa(major), primitives.ButtonDefault, func() {
							ui.Icon(assets.Icon("player-play")).Style(s.Width(14), s.Height(14))
							ui.Text("Resume")
						}).Style(actSize).OnClick(func() {
							a.ResumeJavaDownload(major)
						})
					})
					ui.Show(func() bool { return activeJava(status()) || status() == "paused" }, func() {
						primitives.ButtonContent("Cancel Java "+itoa(major), primitives.ButtonDanger, func() {
							ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
							ui.Text("Cancel")
						}).Style(actSize).OnClick(func() {
							a.CancelJavaDownload(major)
						})
					})
				})
			})
		})
		ui.Show(func() bool { return status() == "failed" }, func() {
			ui.Text(func() string {
				jp := jpOf()
				if jp.Error == "" {
					return "Download failed"
				}
				return jp.Error
			}).Style(errSt)
		})
		ui.Show(func() bool { return status() == "completed" }, func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("circle-check")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Success))
				ui.Text("Ready to use in Settings.").Style(dimSt)
			})
		})
	})
}

func javaStatusLabel(status string) string {
	switch status {
	case "downloading":
		return "Downloading"
	case "paused":
		return "Paused"
	case "verifying":
		return "Verifying download"
	case "extracting":
		return "Extracting files"
	case "completed":
		return "Installed"
	case "failed":
		return "Download failed"
	case "cancelled":
		return "Cancelled"
	}
	return status
}

func javaFraction(jp services.JavaDownloadProgressEvent) float64 {
	if jp.TotalBytes <= 0 {
		return 0
	}
	f := float64(jp.BytesRead) / float64(jp.TotalBytes)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

func javaPercentText(jp services.JavaDownloadProgressEvent) string {
	if jp.TotalBytes <= 0 {
		return "—"
	}
	pct := int(float64(jp.BytesRead) / float64(jp.TotalBytes) * 100)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return itoa(pct) + "%"
}

func javaBytesText(jp services.JavaDownloadProgressEvent) string {
	if jp.TotalBytes <= 0 {
		return fmt.Sprintf("%.1f MB downloaded", float64(jp.BytesRead)/1024/1024)
	}
	return fmt.Sprintf("%.1f MB of %.1f MB downloaded", float64(jp.BytesRead)/1024/1024, float64(jp.TotalBytes)/1024/1024)
}

func consoleBody(a *appmodel.App) {
	logs := a.LogsMemo()
	ui.Box().Style(logBox).Children(func() {
		ui.Show(func() bool { return len(logs.Get()) == 0 }, func() {
			ui.Column().Style(s.Grow(1), s.Height(0), s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
				ui.Icon(assets.Icon("terminal-2")).Style(s.Width(30), s.Height(30), s.TextColor(s.Palette.TextMuted))
				ui.Text("No console output.").Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text("Game logs will appear here while an instance is running.").Style(dimSt, s.TextAlign(s.Center))
			})
		}, func() {
			ui.List(logs, func(l appmodel.LogLine) int { return l.ID }, func(l appmodel.LogLine, _ ui.ListRow) {
				ui.Text(l.Message).Style(s.Of(logRow, logTone(l.Level)))
			}).Label("Console output").Style(s.Grow(1), s.Height(0)).EstimatedRowHeight(20)
		})
	})
}

// runAction runs a panel action off the UI thread. The window context is
// captured here, in the handler, because ui.Current is invalid inside the
// goroutine RunAction starts.
func runAction(a *appmodel.App, id string, act appmodel.Action) {
	c := ui.Current()
	post := func(fn func()) {
		if c != nil {
			c.Post(fn)
			return
		}
		fn()
	}
	a.RunAction(id, act, post, appmodel.ToastSinkFor(c))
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
		c.AddToast(ui.Toast{Title: "Console copied", Type: string(appmodel.ToastSuccess)})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
