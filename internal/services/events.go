package services

import (
	"plumelauncher/internal/runtimes"
)

// EventSink receives typed backend events for the UI seam.
const (
	EventDownloadProgress     = "download-progress"
	EventInstanceState        = "instance-state"
	EventLaunchState          = "launch-state"
	EventLogLine              = "log-line"
	EventJavaDownloadProgress = "java-download-progress"
)

// DownloadProgressEvent is emitted during download operations.
type DownloadProgressEvent struct {
	OperationID  string  `json:"operationId"`
	InstanceID   string  `json:"instanceId"`
	Status       string  `json:"status"`
	FileProgress int     `json:"fileProgress"`
	TotalFiles   int     `json:"totalFiles"`
	ByteProgress int64   `json:"byteProgress"`
	TotalBytes   int64   `json:"totalBytes"`
	Speed        float64 `json:"speed"`
	ETA          float64 `json:"eta"`
	Error        string  `json:"error,omitempty"`
}

// InstanceStateEvent is emitted when instance state changes.
type InstanceStateEvent struct {
	OperationID string `json:"operationId,omitempty"`
	InstanceID  string `json:"instanceId"`
	OldState    string `json:"oldState"`
	NewState    string `json:"newState"`
}

// LaunchStateEvent is emitted during launch lifecycle.
type LaunchStateEvent struct {
	OperationID string `json:"operationId,omitempty"`
	InstanceID  string `json:"instanceId"`
	State       string `json:"state"`
	ExitCode    *int   `json:"exitCode,omitempty"`
	Error       string `json:"error,omitempty"`
}

// LogLineEvent is emitted for console/log output.
type LogLineEvent struct {
	Level       string `json:"level"`
	Message     string `json:"message"`
	OperationID string `json:"operationId,omitempty"`
	InstanceID  string `json:"instanceId,omitempty"`
}

// JavaDownloadProgressEvent is emitted during JDK download operations.
type JavaDownloadProgressEvent = runtimes.JavaDownloadProgressEvent

// Event is one backend event on the seam: name plus typed payload.
type Event struct {
	Name string
	Data any
}

// EventSink is the seam the shell subscribes to once; nil sinks drop events.
type EventSink interface {
	Emit(Event)
}

// SinkFunc adapts a plain Go func to EventSink.
type SinkFunc func(Event)

func (f SinkFunc) Emit(e Event) { f(e) }

// eventFunc is the historical name kept for internal adapters.
type eventFunc = SinkFunc

func emit(sink EventSink, name string, data any) {
	if sink != nil {
		sink.Emit(Event{Name: name, Data: data})
	}
}
