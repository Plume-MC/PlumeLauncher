package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	title *ui.Signal[string]
}

func newApp() *app { return &app{title: ui.NewSignal("Plume Launcher")} }

var page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
var muted = s.TextColor(s.Palette.TextMuted)

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.Text(a.title).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text("Native shell probe").Style(muted)
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Plume Launcher",
			Width:     1600,
			Height:    900,
			MinWidth:  1024,
			MinHeight: 640,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
