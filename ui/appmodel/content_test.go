package appmodel

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func TestLoadContentPopulatesMods(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Content UI", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(instDir, ".minecraft", "mods"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instDir, ".minecraft", "mods", "ui-mod.jar"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := NewApp()
	a.ContentSvc = services.NewContentService(dataRoot, mgr)
	a.LoadContent(inst.ID)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := a.Content.Peek()
		if !st.Loading && len(st.Entries) == 1 {
			if st.Entries[0].Name != "ui-mod.jar" {
				t.Fatalf("entry = %+v", st.Entries[0])
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("content did not load: %+v", a.Content.Peek())
}

func TestSetContentTabValidation(t *testing.T) {
	a := NewApp()
	a.SetContentTab(ContentTabWorlds)
	if a.Content.Peek().Tab != ContentTabWorlds {
		t.Fatalf("tab = %q", a.Content.Peek().Tab)
	}
	a.SetContentTab("bogus")
	if a.Content.Peek().Tab != ContentTabWorlds {
		t.Fatalf("bogus tab must be ignored, tab = %q", a.Content.Peek().Tab)
	}
}

func TestContentToggleAndRemoveActions(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Action Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	modDir := filepath.Join(instDir, ".minecraft", "mods")
	if err := os.MkdirAll(modDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modDir, "ui-mod.jar"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := NewApp()
	a.ContentSvc = services.NewContentService(dataRoot, mgr)
	a.LoadContent(inst.ID)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && len(a.Content.Peek().Entries) != 1 {
		time.Sleep(10 * time.Millisecond)
	}
	if len(a.Content.Peek().Entries) != 1 {
		t.Fatalf("content did not load: %+v", a.Content.Peek())
	}

	a.ToggleContent("mod", "ui-mod.jar")
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(modDir, "ui-mod.jar.disabled")); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(modDir, "ui-mod.jar.disabled")); err != nil {
		t.Fatalf("toggle did not disable file: %v (state %+v)", err, a.Content.Peek())
	}

	a.RequestRemoveContent("mod", "ui-mod.jar")
	if !a.ContentConfirmOpen.Peek() {
		t.Fatal("remove confirmation did not open")
	}
	a.ConfirmContentAction()
	if a.ContentConfirmOpen.Peek() {
		t.Fatal("confirmation should close after confirm")
	}
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(modDir, "ui-mod.jar.disabled")); os.IsNotExist(err) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("file was not removed after confirm")
}

func TestContentBackupAction(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("World UI", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	worldDir := filepath.Join(instDir, ".minecraft", "saves", "UIWorld")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "level.dat"), []byte("level"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := NewApp()
	a.ContentSvc = services.NewContentService(dataRoot, mgr)
	a.LoadContent(inst.ID)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && len(a.Content.Peek().Worlds) != 1 {
		time.Sleep(10 * time.Millisecond)
	}
	if len(a.Content.Peek().Worlds) != 1 {
		t.Fatalf("worlds did not load: %+v", a.Content.Peek())
	}

	a.BackupWorld("UIWorld")
	for time.Now().Before(deadline) {
		if len(a.Content.Peek().Backups) == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("backup did not appear: %+v", a.Content.Peek())
}

func TestContentServerSaveAction(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Server UI", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}

	a := NewApp()
	a.ContentSvc = services.NewContentService(dataRoot, mgr)
	a.LoadContent(inst.ID)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && a.Content.Peek().Loading {
		time.Sleep(10 * time.Millisecond)
	}

	a.SetServerNameDraft("Mine")
	a.SetServerAddressDraft("mc.example.org:25565")
	a.SaveServer()
	for time.Now().Before(deadline) {
		if len(a.Content.Peek().Servers) == 1 {
			if a.Content.Peek().Servers[0].Address != "mc.example.org:25565" {
				t.Fatalf("server = %+v", a.Content.Peek().Servers[0])
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("server did not save: %+v", a.Content.Peek())
}
