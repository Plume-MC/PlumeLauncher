package content

import (
	"context"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

func instancesLoader(v string) instances.LoaderType { return instances.LoaderType(v) }

func TestForgeAndNeoForgeFormatsRoundTrip(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)

	for _, loader := range []string{"forge", "neoforge", "legacyfabric"} {
		source, err := manager.Instances.CreateWithLoaderVersion("Source "+loader, "1.20.1", instancesLoader(loader), "47.3.0")
		if err != nil {
			t.Fatal(err)
		}
		gameDir, _ := manager.GameDir(source.ID)
		writeFileFixture(t, filepath.Join(gameDir, "mods", "a.jar"), "x")
		plume := filepath.Join(t.TempDir(), loader+".plume.zip")
		if _, err := manager.ExportInstance(context.Background(), source.ID, ExportOptions{Format: ExportFormatPlume, DestinationPath: plume}, nil); err != nil {
			t.Fatalf("%s plume export: %v", loader, err)
		}
		res, err := manager.ImportPlumeArchive(context.Background(), plume, "Imported "+loader, nil)
		if err != nil {
			t.Fatalf("%s plume import: %v", loader, err)
		}
		inst, _ := manager.Instances.Get(res.InstanceID)
		if string(inst.Loader) != loader || inst.LoaderVersion != "47.3.0" {
			t.Errorf("%s plume round-trip loader = %q %q", loader, inst.Loader, inst.LoaderVersion)
		}

		prism := filepath.Join(t.TempDir(), loader+"-prism.zip")
		if _, err := manager.ExportInstance(context.Background(), source.ID, ExportOptions{Format: ExportFormatPrism, DestinationPath: prism}, nil); err != nil {
			t.Fatalf("%s prism export: %v", loader, err)
		}
		pres, err := manager.ImportPrism(context.Background(), prism, "Prism "+loader, false, nil)
		if err != nil {
			t.Fatalf("%s prism import: %v", loader, err)
		}
		pinst, _ := manager.Instances.Get(pres.InstanceID)
		if string(pinst.Loader) != loader || pinst.LoaderVersion != "47.3.0" {
			t.Errorf("%s prism round-trip loader = %q %q", loader, pinst.Loader, pinst.LoaderVersion)
		}

		mrpack := filepath.Join(t.TempDir(), loader+".mrpack")
		if _, err := manager.ExportInstance(context.Background(), source.ID, ExportOptions{Format: ExportFormatMRPack, DestinationPath: mrpack}, nil); err != nil {
			t.Fatalf("%s mrpack export: %v", loader, err)
		}
		idx, err := ReadModpackIndex(mrpack)
		if err != nil {
			t.Fatal(err)
		}
		lt, lv, _, ok := idx.Loader()
		want := loader
		if loader == "legacyfabric" {
			want = "fabric"
		}
		if !ok || string(lt) != want || lv != "47.3.0" {
			t.Errorf("%s mrpack manifest loader = %q %q ok=%v, want %q", loader, lt, lv, ok, want)
		}
	}
}
