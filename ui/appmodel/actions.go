package appmodel

import (
	"errors"
	"strings"

	"plumelauncher/internal/services"
)

// Action names the card actions the library can trigger.
type Action string

const (
	ActionPlay    Action = "play"
	ActionInstall Action = "install"
	ActionStop    Action = "stop"
	ActionCancel  Action = "cancel"
	ActionRetry   Action = "retry"
	ActionRepair  Action = "repair"
)

// ToastSink lets the model report action outcomes without importing the
// UI: the shell wires it to Context.Toast (or AddToast for errors).
type ToastSink func(message string, isError bool)

// RunAction performs a card action against HomeService off the UI
// thread, folding the outcome into the model and a toast. The service
// call blocks for downloads/launches, so it runs in a goroutine; the
// caller's Context.Post delivers the toast and busy reset.
func (a *App) RunAction(id string, act Action, post func(func()), toast ToastSink) {
	if a.Home == nil {
		return
	}
	if act != ActionCancel && a.Activity.Peek().BusyID != "" {
		return
	}
	a.SetActivity(func(v *Activity) { v.BusyID = id })
	go func() {
		var err error
		label := ""
		switch act {
		case ActionInstall:
			label = "Install"
			err = a.Home.InstallInstance(id)
		case ActionRetry:
			label = "Retry"
			err = a.Home.RetryInstance(id)
		case ActionRepair:
			label = "Repair"
			err = a.Home.RepairInstance(id)
		case ActionCancel:
			label = "Cancel"
			err = a.Home.CancelInstance(id)
		case ActionPlay:
			label = "Launch"
			err = a.Home.LaunchInstance(id)
		case ActionStop:
			label = "Stop"
			err = a.Home.StopInstance(id)
		}
		done := func() {
			a.SetActivity(func(v *Activity) { v.BusyID = "" })
			if list, listErr := a.Home.ListInstances(); listErr == nil {
				a.SetInstances(list)
			}
			if err != nil {
				var se *services.ServiceError
				if act == ActionCancel && errors.As(err, &se) && se.Code == services.ErrCodeNotFound {
					// The operation finished between the click and the call;
					// clear the stale card instead of surfacing an error.
					a.SetActivity(func(v *Activity) {
						if v.Download != nil && v.Download.InstanceID == id {
							v.Download = nil
						}
					})
					if toast != nil {
						toast("That task already finished.", false)
					}
					return
				}
				msg := label + " failed"
				if strings.Contains(strings.ToLower(err.Error()), "cancel") {
					msg = label + " cancelled"
				}
				if toast != nil {
					toast(msg+": "+err.Error(), true)
				}
				return
			}
			if toast != nil {
				switch act {
				case ActionCancel:
					toast("Cancellation requested", false)
				case ActionPlay:
					toast("Launch started", false)
				case ActionStop:
					toast("Stop requested", false)
				default:
					toast(label+" started", false)
				}
			}
		}
		if post != nil {
			post(done)
		} else {
			done()
		}
	}()
}

var _ = services.Event{}
