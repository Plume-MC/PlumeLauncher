package appmodel

import (
	"errors"
	"strings"
	"time"

	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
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

// ToastKind selects the icon and tone of a window toast.
type ToastKind string

const (
	ToastSuccess ToastKind = "success"
	ToastInfo    ToastKind = "info"
	ToastWarning ToastKind = "warning"
	ToastError   ToastKind = "error"
)

// ToastSink lets the model report action outcomes without importing the
// UI: the view wires it to a window toast.
type ToastSink func(title, description string, kind ToastKind)

// ToastSinkFor builds a ToastSink for the given window context. The
// context must be captured while a handler or view runs, not in a
// goroutine.
func ToastSinkFor(c *ui.Context) ToastSink {
	if c == nil {
		return nil
	}
	return func(title, description string, kind ToastKind) {
		timeout := 4 * time.Second
		if kind == ToastError || kind == ToastWarning {
			timeout = 6 * time.Second
		}
		c.AddToast(ui.Toast{Title: title, Description: description, Type: string(kind), Timeout: timeout})
	}
}

// actionErrorMessage turns a service error into a short, human line.
func actionErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var se *services.ServiceError
	if errors.As(err, &se) {
		switch se.Code {
		case services.ErrCodeConflict:
			return "Minecraft is asking us to slow down a little. Wait a moment, then try again."
		case services.ErrCodeNotFound:
			return "That task already finished."
		case services.ErrCodeCancelled:
			return "The task was cancelled."
		}
		if se.Message != "" {
			return se.Message
		}
	}
	return "Something went wrong talking to Minecraft. Check your connection and try again."
}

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
						toast("That task already finished.", "", ToastInfo)
					}
					return
				}
				if strings.Contains(strings.ToLower(err.Error()), "cancel") {
					if toast != nil {
						toast(label+" cancelled", "The task was stopped.", ToastInfo)
					}
					return
				}
				if toast != nil {
					toast(label+" failed", actionErrorMessage(err), ToastError)
				}
				return
			}
			if toast != nil {
				switch act {
				case ActionCancel:
					// The cancelled operation reports its own outcome, so a
					// request toast here would double up for one activity.
				case ActionPlay:
					toast("Launch started", "", ToastSuccess)
				case ActionStop:
					toast("Stop requested", "", ToastInfo)
				default:
					toast(label+" started", "", ToastSuccess)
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
