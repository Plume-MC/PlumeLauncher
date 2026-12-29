package services_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func newContentServiceFixture(t *testing.T) (*services.ContentService, string, string) {
	t.Helper()
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Svc Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := filepath.Join(instDir, ".minecraft")
	if err := os.MkdirAll(filepath.Join(gameDir, "mods"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gameDir, "mods", "a.jar"), []byte("jarbytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	return services.NewContentService(dataRoot, mgr), inst.ID, gameDir
}

func TestContentServiceListDisableRemove(t *testing.T) {
	svc, id, gameDir := newContentServiceFixture(t)

	entries, err := svc.ListContent(id, "mod")
	if err != nil {
		t.Fatalf("ListContent: %v", err)
	}
	if len(entries) != 1 || entries[0].Name != "a.jar" {
		t.Fatalf("entries = %+v", entries)
	}

	if err := svc.SetContentEnabled(id, "mod", "a.jar", false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "a.jar.disabled")); err != nil {
		t.Fatalf("disabled file missing: %v", err)
	}

	if err := svc.RemoveContent(id, "mod", "a.jar"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "a.jar.disabled")); !os.IsNotExist(err) {
		t.Fatalf("file should be removed, stat err = %v", err)
	}
}

func TestContentServiceMapsNotFound(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)
	err := svc.RemoveContent(id, "mod", "missing.jar")
	var serr *services.ServiceError
	if !errors.As(err, &serr) || serr.Code != services.ErrCodeNotFound {
		t.Fatalf("err = %v, want NOT_FOUND ServiceError", err)
	}
}

func TestContentServiceRejectsBadKind(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)
	if _, err := svc.ListContent(id, "datapack"); err == nil {
		t.Fatal("datapack kind must use ListDatapacks")
	}
	if _, err := svc.ListContent(id, "bogus"); err == nil {
		t.Fatal("bogus kind must error")
	}
}
