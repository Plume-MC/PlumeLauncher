// Package assets embeds the vendored app assets: Geist fonts, the Tabler
// icon set (ICONS.md) and the Solar Ember plume mark/logo.
package assets

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/geist-sans-latin-wght-normal.ttf fonts/geist-mono-latin-wght-normal.ttf fonts/LICENSE-Geist
var fonts embed.FS

//go:embed icons/tabler/*.svg
var iconFiles embed.FS

//go:embed plume-mark.svg plume-mark.png plume-logo.png plume-logo-512.png
var brandFiles embed.FS

//go:embed loaders/*.png
var loaderFiles embed.FS

//go:embed backgrounds/scene-*.png
var sceneFiles embed.FS

// RegisterFonts registers the embedded Geist faces under the theme's
// family names. Call once before the window opens.
func RegisterFonts() {
	register("fonts/geist-sans-latin-wght-normal.ttf", "Geist")
	register("fonts/geist-mono-latin-wght-normal.ttf", "Geist Mono")
}

func register(path, family string) {
	data, err := fonts.ReadFile(path)
	if err != nil {
		log.Fatalf("assets: read %s: %v", path, err)
	}
	if err := ui.RegisterFont(data, family); err != nil {
		log.Fatalf("assets: register %s: %v", family, err)
	}
}

var (
	icons   map[string]*ui.SVG
	mark    *ui.Bitmap
	logo    *ui.Bitmap
	logo512 *ui.Bitmap
	loaders map[string]*ui.Bitmap
	scenes  [SceneCount]sceneSlot
)

type sceneSlot struct {
	once sync.Once
	bmp  *ui.Bitmap
}

func init() {
	icons = map[string]*ui.SVG{}
	entries, err := fs.ReadDir(iconFiles, "icons/tabler")
	if err != nil {
		log.Fatalf("assets: icons: %v", err)
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".svg")
		data, err := iconFiles.ReadFile("icons/tabler/" + e.Name())
		if err != nil {
			log.Fatalf("assets: icon %s: %v", name, err)
		}
		icons[name] = ui.MustParseSVG(data)
	}
	mark = mustBitmap("plume-mark.png")
	logo = mustBitmap("plume-logo.png")
	logo512 = mustBitmap("plume-logo-512.png")
	loaders = map[string]*ui.Bitmap{}
	for _, name := range []string{"vanilla", "fabric", "quilt", "forge", "neoforge", "legacyfabric"} {
		data, err := loaderFiles.ReadFile("loaders/" + name + ".png")
		if err != nil {
			log.Fatalf("assets: loader %s: %v", name, err)
		}
		b, err := ui.DecodeBitmap(data)
		if err != nil {
			log.Fatalf("assets: decode loader %s: %v", name, err)
		}
		loaders[name] = b
	}
}

func mustBitmap(name string) *ui.Bitmap {
	data, err := brandFiles.ReadFile(name)
	if err != nil {
		log.Fatalf("assets: %s: %v", name, err)
	}
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		log.Fatalf("assets: decode %s: %v", name, err)
	}
	return b
}

// Icon returns a parsed Tabler outline icon by file stem (e.g. "player-play").
// Unknown names return nil; callers check before use.
func Icon(name string) *ui.SVG { return icons[name] }

// IconNames lists the vendored icon stems.
func IconNames() []string {
	out := make([]string, 0, len(icons))
	for name := range icons {
		out = append(out, name)
	}
	return out
}

// PlumeMark is the 256px Solar Ember mark (app/taskbar icon source).
func PlumeMark() *ui.Bitmap { return mark }

// Logo is the 256px final logo; Logo512 is the 512px variant.
func Logo() *ui.Bitmap    { return logo }
func Logo512() *ui.Bitmap { return logo512 }

// MarkSVG is the vector mark for crisp scaling in the shell.
func MarkSVG() *ui.SVG {
	data, err := brandFiles.ReadFile("plume-mark.svg")
	if err != nil {
		log.Fatalf("assets: mark svg: %v", err)
	}
	return ui.MustParseSVG(data)
}

// LoaderIcon returns the loader logo for a supported loader; unknown
// loaders fall back to vanilla.
func LoaderIcon(loader string) *ui.Bitmap {
	if b, ok := loaders[loader]; ok {
		return b
	}
	return loaders["vanilla"]
}

// SceneCount is the home spotlight scene pool size.
const SceneCount = 6

// SceneForID returns the stable cover scene for an instance id
// (FNV-1a 64-bit, same hash as app-rust shell/scenes.rs). Scenes decode
// on first use so a launch only pays for the covers on screen.
func SceneForID(id string) *ui.Bitmap {
	var hash uint64 = 14695981039346656037
	for i := 0; i < len(id); i++ {
		hash ^= uint64(id[i])
		hash *= 1099511628211
	}
	idx := int(hash % SceneCount)
	slot := &scenes[idx]
	slot.once.Do(func() {
		name := fmt.Sprintf("backgrounds/scene-%d.png", idx+1)
		data, err := sceneFiles.ReadFile(name)
		if err != nil {
			log.Fatalf("assets: scene %s: %v", name, err)
		}
		b, err := ui.DecodeBitmap(data)
		if err != nil {
			log.Fatalf("assets: decode scene %s: %v", name, err)
		}
		slot.bmp = b
	})
	return slot.bmp
}
