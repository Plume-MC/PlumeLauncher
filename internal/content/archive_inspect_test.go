package content

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPreviewImportDetectsAllFormats(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	plumePath := filepath.Join(dir, "out.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: plumePath}, nil); err != nil {
		t.Fatal(err)
	}
	p, err := manager.PreviewImport(context.Background(), plumePath)
	if err != nil {
		t.Fatalf("preview plume: %v", err)
	}
	if p.Format != ExportFormatPlume || p.MCVersion != "1.21.4" || p.Loader != "fabric" || p.LoaderVersion != "0.20.1" || p.FileCount == 0 {
		t.Fatalf("plume preview = %+v", p)
	}

	prismPath := filepath.Join(dir, "out.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPrism, DestinationPath: prismPath}, nil); err != nil {
		t.Fatal(err)
	}
	p, err = manager.PreviewImport(context.Background(), prismPath)
	if err != nil {
		t.Fatalf("preview prism zip: %v", err)
	}
	if p.Format != ExportFormatPrism || p.MCVersion != "1.21.4" || p.FileCount == 0 {
		t.Fatalf("prism preview = %+v", p)
	}

	prismFolder := filepath.Join(t.TempDir(), "MyPrism")
	writePrismFolder(t, prismFolder, prismMMCPack)
	p, err = manager.PreviewImport(context.Background(), prismFolder)
	if err != nil {
		t.Fatalf("preview prism folder: %v", err)
	}
	if p.Format != ExportFormatPrism || p.MCVersion != "1.20.4" || p.Loader != "fabric" || p.LoaderVersion != "0.15.11" {
		t.Fatalf("prism folder preview = %+v", p)
	}
}

func TestPreviewImportRejectsUnknownAndUnsupportedLoader(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	unknown := filepath.Join(t.TempDir(), "unknown.zip")
	writeZipFixture(t, unknown, map[string]string{"hello.txt": "x"})
	if _, err := manager.PreviewImport(context.Background(), unknown); !errors.Is(err, ErrValidation) {
		t.Fatalf("unknown err = %v", err)
	}
	if _, err := manager.PreviewImport(context.Background(), filepath.Join(t.TempDir(), "nope.zip")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
	forge := filepath.Join(t.TempDir(), "forge.mrpack")
	writeZipFixture(t, forge, map[string]string{"modrinth.index.json": `{"formatVersion":1,"game":"minecraft","name":"Forge","dependencies":{"minecraft":"1.21.4","forge":"52"},"files":[]}`})
	if _, err := manager.PreviewImport(context.Background(), forge); !errors.Is(err, ErrUnsupportedLoader) {
		t.Fatalf("forge err = %v, want ErrUnsupportedLoader", err)
	}
	if _, err := os.Stat(unknown); err != nil {
		t.Fatal(err)
	}
}

func TestImportInstanceDispatchesFormats(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	plumePath := filepath.Join(t.TempDir(), "out.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: plumePath}, nil); err != nil {
		t.Fatal(err)
	}
	res, err := manager.ImportInstance(context.Background(), plumePath, ImportOptions{Name: "Dispatched"}, nil)
	if err != nil || res.InstanceName != "Dispatched" {
		t.Fatalf("dispatch plume res=%+v err=%v", res, err)
	}
	before, _ := manager.Instances.List()
	unknown := filepath.Join(t.TempDir(), "unknown.zip")
	writeZipFixture(t, unknown, map[string]string{"hello.txt": "x"})
	if _, err := manager.ImportInstance(context.Background(), unknown, ImportOptions{}, nil); err == nil {
		t.Fatal("unknown format should fail")
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatal("failed import changed instances")
	}
}
