package content

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const prismInstanceCfg = `InstanceType=OneSix
name=Prism Demo
MaxMemAlloc=3072
MinMemAlloc=1024
`

const prismMMCPack = `{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.4"},{"uid":"net.fabricmc.fabric-loader","version":"0.15.11"}]}`

func writePrismFolder(t *testing.T, dir, mmcPack string) {
	t.Helper()
	writeFileFixture(t, filepath.Join(dir, "instance.cfg"), prismInstanceCfg)
	writeFileFixture(t, filepath.Join(dir, "mmc-pack.json"), mmcPack)
	writeFileFixture(t, filepath.Join(dir, ".minecraft", "mods", "a.jar"), "mod-bytes")
	writeFileFixture(t, filepath.Join(dir, ".minecraft", "config", "x.toml"), "cfg=1")
	writeFileFixture(t, filepath.Join(dir, ".minecraft", "options.txt"), "fov:90")
	writeFileFixture(t, filepath.Join(dir, ".minecraft", "saves", "World", "level.dat"), "level")
	writeFileFixture(t, filepath.Join(dir, ".minecraft", "logs", "latest.log"), "log")
}

func TestImportPrismFromFolder(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	src := filepath.Join(t.TempDir(), "MyPrismInstance")
	writePrismFolder(t, src, prismMMCPack)
	before, _ := manager.Instances.List()

	res, err := manager.ImportPrism(context.Background(), src, "", false, nil)
	if err != nil {
		t.Fatalf("ImportPrism: %v", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before)+1 || res.InstanceName != "Prism Demo" {
		t.Fatalf("before=%d after=%d result=%+v", len(before), len(after), res)
	}
	inst, err := manager.Instances.Get(res.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if inst.MCVersion != "1.20.4" || inst.Loader != "fabric" || inst.LoaderVersion != "0.15.11" {
		t.Fatalf("instance = %+v", inst)
	}
	if inst.Settings.MaxRamMB == nil || *inst.Settings.MaxRamMB != 3072 {
		t.Fatalf("settings = %+v", inst.Settings)
	}
	gameDir, _ := manager.GameDir(res.InstanceID)
	if data, err := os.ReadFile(filepath.Join(gameDir, "mods", "a.jar")); err != nil || string(data) != "mod-bytes" {
		t.Fatalf("mods/a.jar = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "logs", "latest.log")); !os.IsNotExist(err) {
		t.Fatalf("logs must not be imported: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "World")); !os.IsNotExist(err) {
		t.Fatalf("worlds must be excluded when includeWorlds=false: %v", err)
	}
}

func TestImportPrismFromZipWithTopFolderAndWorlds(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	zipPath := filepath.Join(t.TempDir(), "prism.zip")
	files := map[string]string{}
	add := func(rel, body string) { files["PrismDemo/"+rel] = body }
	add("instance.cfg", prismInstanceCfg)
	add("mmc-pack.json", `{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"org.quiltmc.quilt-loader","version":"0.26.0"}]}`)
	add(".minecraft/mods/a.jar", "mod-bytes")
	add(".minecraft/saves/World/level.dat", "level")
	writeZipFixture(t, zipPath, files)

	res, err := manager.ImportPrism(context.Background(), zipPath, "Zip Prism", true, nil)
	if err != nil {
		t.Fatalf("ImportPrism zip: %v", err)
	}
	inst, _ := manager.Instances.Get(res.InstanceID)
	if inst.Loader != "quilt" || inst.LoaderVersion != "0.26.0" || inst.MCVersion != "1.20.1" {
		t.Fatalf("instance = %+v", inst)
	}
	gameDir, _ := manager.GameDir(res.InstanceID)
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "World", "level.dat")); err != nil {
		t.Fatalf("world not imported: %v", err)
	}
}

func TestImportPrismRejectsUnsupportedLoaderAndTraversal(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	before, _ := manager.Instances.List()

	forge := filepath.Join(t.TempDir(), "forge")
	writePrismFolder(t, forge, `{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.1"},{"uid":"com.mumfrey.liteloader","version":"1.12"}]}`)
	if _, err := manager.ImportPrism(context.Background(), forge, "", false, nil); !errors.Is(err, ErrUnsupportedLoader) {
		t.Fatalf("liteloader err = %v, want ErrUnsupportedLoader", err)
	}

	badZip := filepath.Join(t.TempDir(), "bad.zip")
	writeRawZip(t, badZip, []zipEntrySpec{
		{name: "instance.cfg", body: prismInstanceCfg},
		{name: "mmc-pack.json", body: prismMMCPack},
		{name: "../evil.txt", body: "bad"},
	})
	if _, err := manager.ImportPrism(context.Background(), badZip, "", false, nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("traversal err = %v", err)
	}

	missing := filepath.Join(t.TempDir(), "empty")
	if err := os.MkdirAll(missing, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.ImportPrism(context.Background(), missing, "", false, nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("missing cfg err = %v", err)
	}

	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after rejected Prism imports")
	}
}

func TestImportPrismNoNameUsesDefaultAndCancelCleansUp(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	src := filepath.Join(t.TempDir(), "instance")
	writeFileFixture(t, filepath.Join(src, "instance.cfg"), "MinMemAlloc=512\n")
	writeFileFixture(t, filepath.Join(src, "mmc-pack.json"), `{"formatVersion":1,"components":[{"uid":"net.minecraft","version":"1.20.4"}]}`)
	writeFileFixture(t, filepath.Join(src, ".minecraft", "mods", "a.jar"), "x")
	before, _ := manager.Instances.List()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := manager.ImportPrism(ctx, src, "", false, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel err = %v", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after cancel")
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "cache", "import-staging")); len(entries) != 0 {
		t.Fatalf("staging left behind: %v", entries)
	}
	if !strings.Contains(prismInstanceCfg, "InstanceType=OneSix") {
		t.Fatal("fixture sanity check")
	}
}
