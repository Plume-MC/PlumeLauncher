package content

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteWorldBacksUpFirst(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	archive, err := mgr.DeleteWorld(context.Background(), id, "MyWorld")
	if err != nil {
		t.Fatalf("DeleteWorld: %v", err)
	}
	if archive == "" {
		t.Fatal("expected backup archive name")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "MyWorld")); !os.IsNotExist(err) {
		t.Fatalf("world should be deleted, stat err = %v", err)
	}
	backups, err := mgr.ListWorldBackups(id)
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %v, %v", backups, err)
	}
}

func TestDeleteWorldCancelledKeepsWorld(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := mgr.DeleteWorld(ctx, id, "MyWorld"); err == nil {
		t.Fatal("expected cancellation error")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "MyWorld", "level.dat")); err != nil {
		t.Fatalf("world must survive cancelled delete: %v", err)
	}
}

func TestDeleteWorldMissing(t *testing.T) {
	mgr, id, _ := fixtureManager(t)
	if _, err := mgr.DeleteWorld(context.Background(), id, "NoSuchWorld"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
