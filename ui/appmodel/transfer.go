package appmodel

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"plumelauncher/internal/content"

	"github.com/egoist/mygo/ui"
)

// ImportState is the library Import dialog state.
type ImportState struct {
	Open          bool
	SourcePath    string
	Preview       content.ImportPreview
	HasPreview    bool
	PreviewErr    string
	Previewing    bool
	Name          string
	IncludeWorlds bool
	Busy          bool
	Done          int64
	Total         int64
	Error         string
}

func importStatesEqual(x, y ImportState) bool {
	return x.Open == y.Open && x.SourcePath == y.SourcePath && reflect.DeepEqual(x.Preview, y.Preview) &&
		x.HasPreview == y.HasPreview && x.PreviewErr == y.PreviewErr && x.Previewing == y.Previewing &&
		x.Name == y.Name && x.IncludeWorlds == y.IncludeWorlds && x.Busy == y.Busy &&
		x.Done == y.Done && x.Total == y.Total && x.Error == y.Error
}

// ImportJobState tracks an import running in the background. It lives
// outside the dialog state so closing the modal keeps the import and its
// Activity progress visible.
type ImportJobState struct {
	Active       bool
	SourcePath   string
	SourceName   string
	Format       string
	InstanceName string
	Done         int64
	Total        int64
	Error        string
}

// ExportState is the instance-detail Export dialog state.
type ExportState struct {
	Open          bool
	InstanceID    string
	InstanceName  string
	Format        string
	IncludeWorlds bool
	Destination   string
	Busy          bool
	Done          int64
	Total         int64
	Result        string
	Error         string
}

func exportStatesEqual(x, y ExportState) bool {
	return x.Open == y.Open && x.InstanceID == y.InstanceID && x.InstanceName == y.InstanceName &&
		x.Format == y.Format && x.IncludeWorlds == y.IncludeWorlds && x.Destination == y.Destination &&
		x.Busy == y.Busy && x.Done == y.Done && x.Total == y.Total && x.Result == y.Result && x.Error == y.Error
}

// InitTransfer creates import/export signals. Call in NewApp.
func (a *App) InitTransfer() {
	a.Import = ui.NewSignalFunc(ImportState{}, importStatesEqual)
	a.ImportOpen = ui.NewSignal(false)
	a.ImportJob = ui.NewSignal(ImportJobState{})
	a.Export = ui.NewSignalFunc(ExportState{}, exportStatesEqual)
	a.ExportOpen = ui.NewSignal(false)
	a.transferBusy = false
}

func defaultExportDestination(name, format string) string {
	base := strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range base {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', 0:
			b.WriteRune('-')
		default:
			if r >= 32 {
				b.WriteRune(r)
			}
		}
	}
	base = strings.TrimSpace(b.String())
	if base == "" {
		base = "instance"
	}
	ext := ".plume.zip"
	switch format {
	case content.ExportFormatMRPack:
		ext = ".mrpack"
	case content.ExportFormatPrism:
		ext = ".zip"
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return base + ext
	}
	return filepath.Join(home, base+ext)
}

// OpenImport opens the Import dialog with no source chosen yet.
func (a *App) OpenImport() {
	if a.Import == nil || a.ImportOpen == nil {
		return
	}
	a.Import.Set(ImportState{Open: true, IncludeWorlds: true})
	a.ImportOpen.Set(true)
}

// CloseImport hides the Import dialog. An active import keeps running in
// the background and stays visible in Activity → Downloads.
func (a *App) CloseImport() {
	if a.Import == nil {
		return
	}
	if a.ImportOpen != nil {
		a.ImportOpen.Set(false)
	}
	a.Import.Update(func(st ImportState) ImportState { st.Open = false; return st })
}

// PreviewImportSource validates a chosen folder or archive without writing.
func (a *App) PreviewImportSource(path string) {
	if a.Import == nil || a.ContentSvc == nil || a.Import.Peek().Busy || (a.ImportJob != nil && a.ImportJob.Peek().Active) {
		return
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	a.Import.Update(func(st ImportState) ImportState {
		st.SourcePath = path
		st.HasPreview = false
		st.Preview = content.ImportPreview{}
		st.PreviewErr = ""
		st.Previewing = true
		st.Error = ""
		return st
	})
	if a.ImportJob != nil {
		a.ImportJob.Update(func(j ImportJobState) ImportJobState { j.Error = ""; return j })
	}
	svc := a.ContentSvc
	go func() {
		preview, err := svc.PreviewImport(context.Background(), path)
		a.post(func() {
			a.Import.Update(func(st ImportState) ImportState {
				if st.SourcePath != path {
					return st
				}
				st.Previewing = false
				if err != nil {
					st.PreviewErr = err.Error()
					st.Preview = content.ImportPreview{}
					return st
				}
				st.Preview = preview
				st.HasPreview = true
				if strings.TrimSpace(st.Name) == "" {
					st.Name = preview.Name
				}
				st.IncludeWorlds = preview.IncludeWorlds
				return st
			})
		})
	}()
}

// SetImportName edits the target instance name before commit.
func (a *App) SetImportName(name string) {
	if a.Import == nil {
		return
	}
	a.Import.Update(func(st ImportState) ImportState { st.Name = name; return st })
}

// SetImportIncludeWorlds toggles world inclusion before commit.
func (a *App) SetImportIncludeWorlds(include bool) {
	if a.Import == nil {
		return
	}
	a.Import.Update(func(st ImportState) ImportState { st.IncludeWorlds = include; return st })
}

// ClearImportError dismisses a failed import message.
func (a *App) ClearImportError() {
	if a.Import == nil {
		return
	}
	a.Import.Update(func(st ImportState) ImportState { st.Error = ""; return st })
	if a.ImportJob != nil {
		a.ImportJob.Update(func(j ImportJobState) ImportJobState { j.Error = ""; return j })
	}
}

// SubmitImport commits the previewed source as a new instance.
func (a *App) SubmitImport() {
	if a.Import == nil || a.ContentSvc == nil {
		return
	}
	st := a.Import.Peek()
	if st.Busy || (a.ImportJob != nil && a.ImportJob.Peek().Active) || !st.HasPreview || strings.TrimSpace(st.SourcePath) == "" {
		return
	}
	svc := a.ContentSvc
	ctx, cancel := context.WithCancel(context.Background())
	a.transferCancel = cancel
	a.transferBusy = true
	source := st.SourcePath
	name := strings.TrimSpace(st.Name)
	includeWorlds := st.IncludeWorlds
	sourceName := filepath.Base(source)
	format := st.Preview.Format
	if a.ImportJob != nil {
		a.ImportJob.Set(ImportJobState{
			Active:       true,
			SourcePath:   source,
			SourceName:   sourceName,
			Format:       format,
			InstanceName: name,
		})
	}
	a.Import.Update(func(s ImportState) ImportState {
		s.Busy = true
		s.Error = ""
		s.Done = 0
		s.Total = 0
		return s
	})
	progress := func(done, total int64) {
		a.post(func() {
			a.Import.Update(func(s ImportState) ImportState {
				if s.SourcePath != source {
					return s
				}
				s.Done = done
				s.Total = total
				return s
			})
			if a.ImportJob != nil {
				a.ImportJob.Update(func(j ImportJobState) ImportJobState {
					if !j.Active {
						return j
					}
					j.Done = done
					j.Total = total
					return j
				})
			}
		})
	}
	go func() {
		result, err := svc.ImportInstance(ctx, source, name, includeWorlds, progress)
		cancel()
		a.post(func() {
			a.transferCancel = nil
			a.transferBusy = false
			cancelled := isCancelledServiceError(err)
			a.Import.Update(func(s ImportState) ImportState {
				s.Busy = false
				if err != nil && !cancelled {
					s.Error = err.Error()
				}
				return s
			})
			if a.ImportJob != nil {
				a.ImportJob.Update(func(j ImportJobState) ImportJobState {
					j.Active = false
					if err != nil && !cancelled {
						j.Error = err.Error()
					}
					return j
				})
			}
			if err != nil {
				return
			}
			a.ImportOpen.Set(false)
			a.Import.Update(func(s ImportState) ImportState { s.Open = false; return s })
			if a.Home != nil {
				if list, listErr := a.Home.ListInstances(); listErr == nil {
					a.SetInstances(list)
				}
			}
			if a.Selected != nil && result.InstanceID != "" {
				a.Selected.Set(result.InstanceID)
			}
			if a.Home != nil && a.Home.Registry != nil && result.InstanceID != "" {
				newID := result.InstanceID
				go func() {
					_ = a.Home.InstallInstance(newID)
					a.post(func() {
						if list, listErr := a.Home.ListInstances(); listErr == nil {
							a.SetInstances(list)
						}
					})
				}()
			}
		})
	}()
}

// CancelTransfer cancels a running import or export.
func (a *App) CancelTransfer() {
	if a.transferCancel != nil {
		a.transferCancel()
	}
}

// CancelImport cancels the active background import, if any.
func (a *App) CancelImport() {
	if a.ImportJob != nil && !a.ImportJob.Peek().Active {
		return
	}
	a.CancelTransfer()
}

// OpenExport opens the Export dialog for the instance shown in detail.
func (a *App) OpenExport() {
	if a.Export == nil || a.ExportOpen == nil {
		return
	}
	d := a.Detail.Peek()
	if d.ID == "" {
		return
	}
	a.Export.Set(ExportState{
		Open:         true,
		InstanceID:   d.ID,
		InstanceName: d.Name,
		Format:       content.ExportFormatPlume,
		Destination:  defaultExportDestination(d.Name, content.ExportFormatPlume),
	})
	a.ExportOpen.Set(true)
}

// CloseExport hides the Export dialog unless an export is running.
func (a *App) CloseExport() {
	if a.Export == nil || a.Export.Peek().Busy {
		return
	}
	a.ExportOpen.Set(false)
	a.Export.Update(func(st ExportState) ExportState { st.Open = false; return st })
}

// SetExportFormat switches the archive format and updates the default file
// name when the user has not typed a custom destination.
func (a *App) SetExportFormat(format string) {
	if a.Export == nil {
		return
	}
	if format != content.ExportFormatPlume && format != content.ExportFormatMRPack && format != content.ExportFormatPrism {
		return
	}
	a.Export.Update(func(st ExportState) ExportState {
		previousDefault := defaultExportDestination(st.InstanceName, st.Format)
		st.Format = format
		if strings.TrimSpace(st.Destination) == "" || strings.TrimSpace(st.Destination) == previousDefault {
			st.Destination = defaultExportDestination(st.InstanceName, format)
		}
		st.Error = ""
		st.Result = ""
		return st
	})
}

// SetExportIncludeWorlds toggles world inclusion in the export.
func (a *App) SetExportIncludeWorlds(include bool) {
	if a.Export == nil {
		return
	}
	a.Export.Update(func(st ExportState) ExportState { st.IncludeWorlds = include; return st })
}

// SetExportDestination updates the destination path.
func (a *App) SetExportDestination(path string) {
	if a.Export == nil {
		return
	}
	a.Export.Update(func(st ExportState) ExportState { st.Destination = path; return st })
}

// SubmitExport writes the instance archive in the background.
func (a *App) SubmitExport() {
	if a.Export == nil || a.ContentSvc == nil {
		return
	}
	st := a.Export.Peek()
	if st.Busy || st.InstanceID == "" || strings.TrimSpace(st.Destination) == "" {
		return
	}
	svc := a.ContentSvc
	ctx, cancel := context.WithCancel(context.Background())
	a.transferCancel = cancel
	a.transferBusy = true
	instanceID := st.InstanceID
	format := st.Format
	destination := st.Destination
	includeWorlds := st.IncludeWorlds
	a.Export.Update(func(s ExportState) ExportState {
		s.Busy = true
		s.Error = ""
		s.Result = ""
		s.Done = 0
		s.Total = 0
		return s
	})
	progress := func(done, total int64) {
		a.post(func() {
			a.Export.Update(func(s ExportState) ExportState {
				if s.InstanceID != instanceID {
					return s
				}
				s.Done = done
				s.Total = total
				return s
			})
		})
	}
	go func() {
		result, err := svc.ExportInstance(ctx, instanceID, format, destination, includeWorlds, progress)
		cancel()
		a.post(func() {
			a.transferCancel = nil
			a.transferBusy = false
			a.Export.Update(func(s ExportState) ExportState {
				s.Busy = false
				if err != nil {
					if !isCancelledServiceError(err) {
						s.Error = err.Error()
					}
					return s
				}
				s.Result = result.Path
				return s
			})
		})
	}()
}
