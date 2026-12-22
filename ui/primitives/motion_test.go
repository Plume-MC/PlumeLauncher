package primitives

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReducedMotionJumpsAnimation(t *testing.T) {
	var x *ui.Animated
	makeView := func() func() {
		return func() {
			x = ui.NewAnimated(0, ui.Smooth)
			ui.Box().Style(ui.Animate(PanelTransition), PanelEnter, ui.LivePose(ui.AnimatedPose{Y: x})).Children(func() {
				ui.Text("Moving")
			})
			ui.ButtonBase().Label("Go").OnClick(func() { x.Set(24) }).Children(func() {
				ui.Text("Go")
			})
		}
	}
	// Full motion: the value still travels after one frame, and arrives
	// once time advances.
	tt := ui.NewTester(makeView(), 300, 200)
	tt.SetReduceMotion(false)
	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if x.Peek() != 24 {
		t.Fatalf("full motion must settle at 24, got %v", x.Peek())
	}
	// Reduced motion: the same change lands at once.
	tt2 := ui.NewTester(makeView(), 300, 200)
	tt2.SetReduceMotion(true)
	if err := tt2.Click("Go"); err != nil {
		t.Fatal(err)
	}
	tt2.Frame()
	if x.Peek() != 24 {
		t.Fatalf("reduced motion must jump to 24, got %v", x.Peek())
	}
}
