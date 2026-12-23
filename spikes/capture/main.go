package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func view() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(10)).Children(func() {
		ui.Text("Spike capture probe").Style(s.FontSize(20), s.FontWeight(s.Bold))
		ui.PrimaryButton("Probe action")
	})
}

func main() {
	out := os.Getenv("SPIKE_SHOT")
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: "Spike capture", Width: 1024, Height: 640,
			MinWidth: 1024, MinHeight: 640, Content: ui.View(view),
		})
		win.OnReadyToShow(func() {
			go func() {
				png, err := win.CapturePage()
				if err != nil {
					log.Fatalf("capture: %v", err)
				}
				if out == "" {
					out = "capture.png"
				}
				if err := os.WriteFile(out, png, 0o644); err != nil {
					log.Fatal(err)
				}
				log.Printf("wrote %s (%d bytes)", out, len(png))
				win.Close()
			}()
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
