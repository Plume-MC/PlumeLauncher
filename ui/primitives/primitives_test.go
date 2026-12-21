package primitives

import (
	"testing"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"
)

func TestButtonClickFires(t *testing.T) {
	clicked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Button("Save").OnClick(func() { clicked.Set(true) })
	}, 320, 200)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if !clicked.Peek() {
		t.Fatal("primary button click did not fire")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestInputTypesIntoSignal(t *testing.T) {
	name := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Input(name).Label("Name")
			ui.Textf("%s", name)
		})
	}, 320, 200)
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada")
	if !tt.HasText("Ada") {
		t.Errorf("typed text missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestSwitchTogglesSignal(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Switch(on, "Presence")
	}, 320, 200)
	if err := tt.Click("Presence"); err != nil {
		t.Fatal(err)
	}
	if !on.Peek() {
		t.Fatal("switch did not turn on")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestSelectShowsChosenAfterClick(t *testing.T) {
	size := ui.NewSignal("Medium")
	tt := ui.NewTester(func() {
		Select(size, []string{"Small", "Medium", "Large"}, func(v string) string { return v })
	}, 320, 200)
	if err := tt.Click("Medium"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	if got := size.Peek(); got != "Large" {
		t.Errorf("selected = %q, want Large", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestBadgeShowsText(t *testing.T) {
	tt := ui.NewTester(func() {
		Badge("Ready", s.Palette.Accent)
	}, 320, 200)
	if !tt.HasText("Ready") {
		t.Errorf("badge text missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}
