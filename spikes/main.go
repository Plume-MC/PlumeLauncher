package main

import (
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type instance struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MCVersion string `json:"mcVersion"`
	Loader    string `json:"loader"`
	State     string `json:"state"`
}

type app struct {
	items       *ui.Signal[[]instance]
	data        string
	dialogOpen  *ui.Signal[bool]
	alertOpen   *ui.Signal[bool]
	sheetOpen   *ui.Signal[bool]
	alertResult *ui.Signal[string]
	allowClose  bool
	dummyCmd    *exec.Cmd
}

func newApp() *app {
	root := os.Getenv("PLUME_DATA_ROOT")
	if root == "" {
		root = os.Getenv("PLUME_SPIKE_DATA_ROOT")
	}
	a := &app{items: ui.NewSignalFunc[[]instance](nil, slices.Equal), data: root, dialogOpen: ui.NewSignal(false), alertOpen: ui.NewSignal(false), sheetOpen: ui.NewSignal(false), alertResult: ui.NewSignal("")}
	a.load()
	return a
}

func (a *app) load() {
	if a.data == "" {
		return
	}
	entries, err := os.ReadDir(filepath.Join(a.data, "instances"))
	if err != nil {
		return
	}
	var list []instance
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(a.data, "instances", e.Name(), "instance.json"))
		if err != nil {
			continue
		}
		var inst instance
		if json.Unmarshal(b, &inst) == nil && inst.ID != "" {
			list = append(list, inst)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	a.items.Set(list)
}

var page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
var muted = s.TextColor(s.Palette.TextMuted)
var card = s.Of(s.Padding(12), s.Gap(4), s.Radius(8))

func (a *app) count() *ui.Memo[int] {
	return ui.NewMemoFunc(func() int { return len(a.items.Get()) }, func(x, y int) bool { return x == y })
}

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.Text("Plume Launcher").Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Textf("%d instances", a.count()).Style(muted)
		a.overlays()
		ui.GridView(a.items, func(i instance) string { return i.ID }, func(i instance, _ ui.ListRow) {
			ui.Column().Style(card).Children(func() {
				ui.Text(i.Name).Style(s.FontWeight(s.Bold))
				ui.Text(i.MCVersion + " - " + i.Loader).Style(muted)
				ui.Text(i.State).Style(muted)
			})
		}).CellSize(240, 120).Label("Instances").Style(s.Grow(1), s.Height(0))
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Plume Launcher",
			Width:     1600,
			Height:    900,
			MinWidth:  1024,
			MinHeight: 640,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.installCloseGuard(win)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
