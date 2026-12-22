package primitives

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Motion tokens (step 5): one curve for panels, one for fades. Every
// animation in the app rides these so the A-6 reduce-motion setting
// gates all of it through the window's MotionSetting.
var (
	AnimPanel = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)}
	AnimFade  = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}

	PanelTransition  = &ui.Transition{Animation: AnimPanel, Pose: true, Opacity: true}
	FadeTransition   = &ui.Transition{Animation: AnimFade, Pose: true, Opacity: true, Colors: true}
	SpringTransition = &ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true}

	PanelAnimate = ui.Animate(PanelTransition)
	FadeAnimate  = ui.Animate(FadeTransition)

	// LuxeAnimate is the hover/press feedback transition: pose, colors,
	// shadow and opacity on the panel expo-out curve (reduced-motion
	// gated by the window's MotionSetting like every app animation).
	LuxeAnimate = ui.Animate(&ui.Transition{Animation: AnimPanel, Pose: true, Colors: true, Shadow: true, Opacity: true})

	PanelEnter = s.Enter(s.Opacity(0), s.Y(14), s.Scale(0.98))
	PanelExit  = s.Exit(s.Opacity(0), s.Y(10), s.Scale(0.99))
	FadeEnter  = s.Enter(s.Opacity(0))
	FadeExit   = s.Exit(s.Opacity(0))
)
