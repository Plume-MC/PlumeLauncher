package content

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupWorldCreatesValidZip(t *testing.T) {
	mgr, id, _ := fixtureManager(t)

	name, err := mgr.BackupWorld(context.Background(), id, "MyWorld")
	if err != nil {
		t.Fatalf("BackupWorld: %v", err)
	}
	if !strings.HasPrefix(name, "MyWorld-") || !strings.HasSuffix(name, ".zip") {
		t.Fatalf("backup name = %q", name)
	}

	backupDir, err := mgr.backupDirFor(id)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(filepath.Join(backupDir, name))
	if err != nil {
		t.Fatalf("open backup zip: %v", err)
	}
	defer zr.Close()
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	if !found["level.dat"] || !found["datapacks/data-pack.zip"] {
		t.Errorf("backup entries = %v", found)
	}

	backups, err := mgr.ListWorldBackups(id)
	if err != nil || len(backups) != 1 || backups[0] != name {
		t.Errorf("ListWorldBackups = %v, %v", backups, err)
	}
}

func TestBackupWorldCancelledLeavesNoArchive(t *testing.T) {
	mgr, id, _ := fixtureManager(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := mgr.BackupWorld(ctx, id, "MyWorld"); err == nil {
		t.Fatal("expected cancellation error")
	}
	backupDir, err := mgr.backupDirFor(id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 0 {
		names := []string{}
		for _, e := range raw {
			names = append(names, e.Name())
		}
		t.Errorf("cancelled backup left files: %v", names)
	}
}
