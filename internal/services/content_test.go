package services_test

import (
	"context"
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

func TestContentServiceWorldBackupAndDelete(t *testing.T) {
	svc, id, gameDir := newContentServiceFixture(t)
	worldDir := filepath.Join(gameDir, "saves", "SvcWorld")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "level.dat"), []byte("level"), 0o644); err != nil {
		t.Fatal(err)
	}

	worlds, err := svc.ListWorlds(id)
	if err != nil || len(worlds) != 1 || worlds[0].Name != "SvcWorld" {
		t.Fatalf("ListWorlds = %+v, %v", worlds, err)
	}

	archive, err := svc.DeleteWorld(context.Background(), id, "SvcWorld")
	if err != nil {
		t.Fatalf("DeleteWorld: %v", err)
	}
	if archive == "" {
		t.Fatal("expected backup archive name")
	}
	if _, err := os.Stat(worldDir); !os.IsNotExist(err) {
		t.Fatalf("world should be deleted, stat err = %v", err)
	}
	backups, err := svc.ListWorldBackups(id)
	if err != nil || len(backups) != 1 {
		t.Fatalf("ListWorldBackups = %v, %v", backups, err)
	}
}

func TestContentServiceServerCrud(t *testing.T) {
	svc, id, _ := newContentServiceFixture(t)

	if err := svc.AddServer(id, "Mine", "mc.example.org:25565"); err != nil {
		t.Fatalf("AddServer: %v", err)
	}
	entries, err := svc.ListServers(id)
	if err != nil || len(entries) != 1 || entries[0].Name != "Mine" {
		t.Fatalf("ListServers = %+v, %v", entries, err)
	}
	if err := svc.UpdateServer(id, 0, "Mine 2", "mc2.example.org"); err != nil {
		t.Fatalf("UpdateServer: %v", err)
	}
	entries, _ = svc.ListServers(id)
	if len(entries) != 1 || entries[0].Address != "mc2.example.org" {
		t.Fatalf("after update = %+v", entries)
	}
	if err := svc.RemoveServer(id, 0); err != nil {
		t.Fatalf("RemoveServer: %v", err)
	}
	entries, _ = svc.ListServers(id)
	if len(entries) != 0 {
		t.Fatalf("after remove = %+v", entries)
	}
}

func TestContentServiceScreenshotRemove(t *testing.T) {
	svc, id, gameDir := newContentServiceFixture(t)
	shotsDir := filepath.Join(gameDir, "screenshots")
	if err := os.MkdirAll(shotsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shotsDir, "svc-shot.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Non-image files are not listed, but removal by name still works.
	if err := svc.RemoveScreenshot(id, "svc-shot.txt"); err != nil {
		t.Fatalf("RemoveScreenshot: %v", err)
	}
	if _, err := os.Stat(filepath.Join(shotsDir, "svc-shot.txt")); !os.IsNotExist(err) {
		t.Fatalf("screenshot should be removed, stat err = %v", err)
	}
	if err := svc.OpenScreenshot(id, "missing.png"); err == nil {
		t.Fatal("open missing screenshot must error")
	}
}

func TestContentServiceBackupCancelledMapsCode(t *testing.T) {
	svc, id, gameDir := newContentServiceFixture(t)
	worldDir := filepath.Join(gameDir, "saves", "CancelWorld")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "level.dat"), []byte("level"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.BackupWorld(ctx, id, "CancelWorld")
	var serr *services.ServiceError
	if !errors.As(err, &serr) || serr.Code != services.ErrCodeCancelled {
		t.Fatalf("err = %v, want CANCELLED ServiceError", err)
	}
	if _, err := os.Stat(filepath.Join(worldDir, "level.dat")); err != nil {
		t.Fatalf("world must survive cancelled backup: %v", err)
	}
}
