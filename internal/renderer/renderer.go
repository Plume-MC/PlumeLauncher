// Package renderer persists the launcher window renderer preference in
// [dataRoot]/renderer.json, mirroring app-rust. Resolution order:
// PLUME_RENDERER env > renderer.json > auto. Applying a mode only sets
// MYGO_GPU in the process environment before the first window; MyGo
// reads it when choosing devices, so changes apply after restart.
package renderer

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Mode is the launcher renderer preference.
type Mode string

const (
	Auto Mode = "auto"
	CPU  Mode = "cpu"
	GPU  Mode = "gpu"
)

const fileName = "renderer.json"
const envName = "PLUME_RENDERER"

// Parse validates a mode string; unknown values mean auto.
func Parse(s string) Mode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "cpu":
		return CPU
	case "gpu":
		return GPU
	default:
		return Auto
	}
}

func parseStrict(s string) (Mode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "auto":
		return Auto, true
	case "cpu":
		return CPU, true
	case "gpu":
		return GPU, true
	}
	return Auto, false
}

// Load reads the persisted mode; a missing file means auto.
func Load(dataRoot string) (Mode, error) {
	data, err := os.ReadFile(filepath.Join(dataRoot, fileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Auto, nil
		}
		return Auto, err
	}
	var obj struct {
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return Auto, err
	}
	if obj.Mode == "" {
		return Auto, errors.New("renderer.json: missing string field \"mode\"")
	}
	return Parse(obj.Mode), nil
}

// Save writes the mode atomically.
func Save(dataRoot string, mode Mode) error {
	payload, err := json.Marshal(struct {
		Mode string `json:"mode"`
	}{Mode: string(Parse(string(mode)))})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataRoot, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dataRoot, ".renderer.json-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, filepath.Join(dataRoot, fileName))
}

// Resolve picks the effective mode: a valid PLUME_RENDERER env value
// wins, then the persisted file, then auto.
func Resolve(dataRoot string) Mode {
	if v, ok := os.LookupEnv(envName); ok {
		if mode, valid := parseStrict(v); valid {
			return mode
		}
	}
	mode, err := Load(dataRoot)
	if err != nil {
		return Auto
	}
	return mode
}

// Apply translates the mode into the process environment MyGo reads at
// window creation. A MYGO_GPU already set by the user always wins.
// GPU mode only sets MYGO_GPU=1 on Linux, where it forces Vulkan even
// on software drivers; elsewhere GPU is already the default path.
func Apply(mode Mode) {
	if _, set := os.LookupEnv("MYGO_GPU"); set {
		return
	}
	switch Parse(string(mode)) {
	case CPU:
		_ = os.Setenv("MYGO_GPU", "0")
	case GPU:
		if runtime.GOOS == "linux" {
			_ = os.Setenv("MYGO_GPU", "1")
		}
	}
}
