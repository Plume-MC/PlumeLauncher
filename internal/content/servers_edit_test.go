package content

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func readServersDoc(t *testing.T, path string) *serversDocument {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := parseServersDocument(data)
	if err != nil {
		t.Fatalf("parse servers.dat: %v", err)
	}
	return doc
}

func TestAddServerCreatesFileWhenMissing(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	if err := mgr.AddServer(id, "Mine", "mc.example.org"); err != nil {
		t.Fatalf("AddServer: %v", err)
	}
	entries, err := mgr.ListServers(id)
	if err != nil || len(entries) != 1 || entries[0].Address != "mc.example.org" {
		t.Fatalf("entries = %+v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "servers.dat")); err != nil {
		t.Fatalf("servers.dat missing: %v", err)
	}
}

func TestUpdateServerPreservesUnknownTagsAndBacksUp(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	path := filepath.Join(gameDir, "servers.dat")
	original := handcraftedServersDat()
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := mgr.UpdateServer(id, 0, "Renamed SMP", "play.example.com:25565"); err != nil {
		t.Fatalf("UpdateServer: %v", err)
	}

	doc := readServersDoc(t, path)
	list := doc.serversList()
	if list == nil || len(list.Items) != 2 {
		t.Fatalf("list = %+v", list)
	}
	tags := list.Items[0].([]nbtTag)
	entry := entryFromCompound(tags)
	if entry.Name != "Renamed SMP" {
		t.Errorf("entry name = %+v", entry)
	}
	foundMotd := false
	for _, tag := range tags {
		if tag.Name == "motd" && tag.Value == "unknown field must survive" {
			foundMotd = true
		}
	}
	if !foundMotd {
		t.Errorf("unknown motd tag lost: %+v", tags)
	}
	foundRoot := false
	for _, tag := range doc.root {
		if tag.Name == "futureRootTag" && tag.Value == int32(42) {
			foundRoot = true
		}
	}
	if !foundRoot {
		t.Errorf("unknown root tag lost: %+v", doc.root)
	}

	bak, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if string(bak) != string(original) {
		t.Error("backup does not match the pre-edit file")
	}
}

func TestRemoveServerAndValidation(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	if err := os.WriteFile(filepath.Join(gameDir, "servers.dat"), handcraftedServersDat(), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := mgr.RemoveServer(id, 0); err != nil {
		t.Fatalf("RemoveServer: %v", err)
	}
	entries, err := mgr.ListServers(id)
	if err != nil || len(entries) != 1 || entries[0].Name != "Local" {
		t.Fatalf("entries = %+v, %v", entries, err)
	}

	if err := mgr.RemoveServer(id, 5); !errors.Is(err, ErrNotFound) {
		t.Errorf("remove OOB err = %v, want ErrNotFound", err)
	}
	if err := mgr.AddServer(id, "", "mc.example.org"); !errors.Is(err, ErrValidation) {
		t.Errorf("empty name err = %v, want ErrValidation", err)
	}
	if err := mgr.AddServer(id, "Bad Addr", "has space:25565"); !errors.Is(err, ErrValidation) {
		t.Errorf("space address err = %v, want ErrValidation", err)
	}
}
