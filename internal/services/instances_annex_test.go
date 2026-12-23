package services

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"plumelauncher/internal/instances"
)

func svcPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 300, 150))
	img.Set(10, 10, color.RGBA{R: 255, G: 77, B: 46, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestInstanceServiceRenameAndIcon(t *testing.T) {
	root := t.TempDir()
	mgr := instances.NewManager(root, instances.DefaultLauncherDefaults())
	inst, _ := mgr.Create("Old", "1.21.4", instances.LoaderVanilla)
	svc := &InstanceService{DataRoot: root, Manager: mgr}

	if err := svc.RenameInstance(inst.ID, "  "); err == nil {
		t.Fatal("blank rename must fail validation")
	}
	if err := svc.RenameInstance(inst.ID, "Renamed"); err != nil {
		t.Fatalf("RenameInstance: %v", err)
	}
	got, _ := mgr.Get(inst.ID)
	if got.Name != "Renamed" {
		t.Fatalf("name = %q", got.Name)
	}

	if err := svc.SetInstanceIcon(inst.ID, []byte("garbage")); err == nil {
		t.Fatal("invalid image must fail")
	}
	if err := svc.SetInstanceIcon(inst.ID, svcPNG(t)); err != nil {
		t.Fatalf("SetInstanceIcon: %v", err)
	}
	data, err := svc.InstanceIconBytes(inst.ID)
	if err != nil || len(data) == 0 {
		t.Fatalf("icon bytes: %v len=%d", err, len(data))
	}
	if err := svc.ClearInstanceIcon(inst.ID); err != nil {
		t.Fatalf("ClearInstanceIcon: %v", err)
	}
	if data, _ := svc.InstanceIconBytes(inst.ID); data != nil {
		t.Fatalf("icon bytes after clear = %d", len(data))
	}
	if err := svc.RenameInstance("missing", "X"); err == nil {
		t.Fatal("missing id must fail")
	}
}
