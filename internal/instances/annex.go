package instances

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"

	_ "golang.org/x/image/webp"
	"os"
	"path/filepath"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
)

// Rename changes only the display name; the on-disk folder keeps its slug
// (annex A-3).
func (m *Manager) Rename(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("instance name is required")
	}
	inst, err := m.load(id)
	if err != nil {
		return err
	}
	inst.Name = name
	inst.UpdatedAt = time.Now()
	return m.save(inst)
}

// SetIcon decodes image bytes, center-crops to 1:1, resizes to 256px and
// writes icon.png atomically into the instance folder (annex A-4).
func (m *Manager) SetIcon(id string, data []byte) error {
	encoded, err := encodeSquareIcon(data)
	if err != nil {
		return err
	}
	dir, err := m.findDir(id)
	if err != nil {
		return err
	}
	if err := writeBytesAtomic(filepath.Join(dir, "icon.png"), encoded); err != nil {
		return err
	}
	inst, err := m.load(id)
	if err != nil {
		return err
	}
	inst.IconPath = "icon.png"
	inst.IconSource = ""
	inst.UpdatedAt = time.Now()
	return m.save(inst)
}

// ClearIcon removes the custom icon file and clears iconPath (annex A-4).
func (m *Manager) ClearIcon(id string) error {
	dir, err := m.findDir(id)
	if err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(dir, "icon.png"))
	inst, err := m.load(id)
	if err != nil {
		return err
	}
	inst.IconPath = ""
	inst.IconSource = ""
	inst.UpdatedAt = time.Now()
	return m.save(inst)
}

// IconBytes returns the stored icon bytes, or nil when none is set.
func (m *Manager) IconBytes(id string) ([]byte, error) {
	inst, err := m.load(id)
	if err != nil {
		return nil, err
	}
	if inst.IconPath == "" {
		return nil, nil
	}
	dir, err := m.findDir(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, inst.IconPath))
	if err != nil {
		return nil, nil
	}
	return data, nil
}

func encodeSquareIcon(data []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("decode image: empty image")
	}
	side := min(w, h)
	left := (w - side) / 2
	top := (h - side) / 2
	cropped := image.NewRGBA(image.Rect(0, 0, side, side))
	xdraw.Draw(cropped, cropped.Bounds(), src, image.Pt(b.Min.X+left, b.Min.Y+top), xdraw.Src)
	resized := image.NewRGBA(image.Rect(0, 0, 256, 256))
	xdraw.CatmullRom.Scale(resized, resized.Bounds(), cropped, cropped.Bounds(), xdraw.Over, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, resized); err != nil {
		return nil, fmt.Errorf("encode icon: %w", err)
	}
	return buf.Bytes(), nil
}

func writeBytesAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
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
	return os.Rename(tmpName, path)
}

// MarkPlayed records the session start for an instance (annex A-1).
func (m *Manager) MarkPlayed(id string, at time.Time) error {
	inst, err := m.load(id)
	if err != nil {
		return err
	}
	started := at
	inst.LastPlayedAt = &started
	inst.UpdatedAt = at
	return m.save(inst)
}

// AccumulatePlaytime adds a finished session's seconds (annex A-1).
// Non-positive values are ignored so finalizing twice cannot subtract.
func (m *Manager) AccumulatePlaytime(id string, seconds int64) error {
	if seconds <= 0 {
		return nil
	}
	inst, err := m.load(id)
	if err != nil {
		return err
	}
	inst.PlaytimeSeconds += seconds
	inst.UpdatedAt = time.Now()
	return m.save(inst)
}
