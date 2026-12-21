package library

import (
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func instancesLoader(v string) instances.LoaderType { return instances.LoaderType(v) }

func instancesState(v string) instances.InstanceState { return instances.InstanceState(v) }

func stateLabelText(v string) string { return stateLabel(instances.InstanceState(v)) }

func mygoDialogOpen() ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:   "Pick instance icon",
		Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg"}}},
	})
}

func draftValue(d appmodel.SettingsDraft, key string) string {
	switch key {
	case "minRamMB":
		return d.MinRamMB
	case "maxRamMB":
		return d.MaxRamMB
	case "resolutionW":
		return d.ResolutionW
	case "resolutionH":
		return d.ResolutionH
	case "javaPath":
		return d.JavaPath
	case "jvmArgs":
		return d.JVMArgs
	case "windowMode":
		return d.WindowMode
	case "gpuPreference":
		return d.GPUPreference
	case "wrapperCommand":
		return d.WrapperCommand
	}
	return ""
}

func setDraftValue(d *appmodel.SettingsDraft, key, v string) {
	switch key {
	case "minRamMB":
		d.MinRamMB = v
	case "maxRamMB":
		d.MaxRamMB = v
	case "resolutionW":
		d.ResolutionW = v
	case "resolutionH":
		d.ResolutionH = v
	case "javaPath":
		d.JavaPath = v
	case "jvmArgs":
		d.JVMArgs = v
	case "windowMode":
		d.WindowMode = v
	case "gpuPreference":
		d.GPUPreference = v
	case "wrapperCommand":
		d.WrapperCommand = v
	}
}

// DiscardDialog is the unsaved-changes confirmation for the detail sheet.
func DiscardDialog(a *appmodel.App) {
	ui.AlertDialog(a.DiscardOpen, "Discard unsaved changes?", "Your instance settings changes will be lost.",
		ui.AlertButton{Label: "Keep editing", OnClick: func() { a.CancelDiscard() }},
		ui.AlertButton{Label: "Discard", Destructive: true, OnClick: func() { a.DiscardAndClose() }},
	)
}
