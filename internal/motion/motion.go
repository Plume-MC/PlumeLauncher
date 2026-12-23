// Package motion persists the annex A-6 reduced-motion preference in
// [dataRoot]/motion.json. The on-disk shape follows app-rust: a bare JSON
// true / false / null (null = follow the system). The documented object
// form {"mode": "follow-system|reduced|full"} is accepted on read too.
package motion

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Mode is the tri-state motion preference.
type Mode string

const (
	FollowSystem Mode = "follow-system"
	Reduced      Mode = "reduced"
	Full         Mode = "full"
)

const fileName = "motion.json"

// Parse validates a mode string; empty means follow-system.
func Parse(s string) Mode {
	switch s {
	case "reduced":
		return Reduced
	case "full":
		return Full
	default:
		return FollowSystem
	}
}

// Load reads the persisted mode; a missing file means follow-system.
func Load(dataRoot string) (Mode, error) {
	data, err := os.ReadFile(filepath.Join(dataRoot, fileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return FollowSystem, nil
		}
		return FollowSystem, err
	}
	var bare *bool
	if err := json.Unmarshal(data, &bare); err == nil {
		if bare == nil {
			return FollowSystem, nil
		}
		if *bare {
			return Reduced, nil
		}
		return Full, nil
	}
	var obj struct {
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return FollowSystem, err
	}
	return Parse(obj.Mode), nil
}

// Save writes the mode atomically in app-rust's bare form.
func Save(dataRoot string, mode Mode) error {
	var v *bool
	switch mode {
	case Reduced:
		t := true
		v = &t
	case Full:
		f := false
		v = &f
	default:
		v = nil
	}
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	dir := dataRoot
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".motion.json-*.tmp")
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
	return os.Rename(tmpName, filepath.Join(dir, fileName))
}
