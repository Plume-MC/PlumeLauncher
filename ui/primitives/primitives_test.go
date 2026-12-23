package primitives

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonClickFires(t *testing.T) {
	clicked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Button("Save", ButtonPrimary).OnClick(func() { clicked.Set(true) })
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

func TestButtonContentKeepsAccessibleName(t *testing.T) {
	tt := ui.NewTester(func() {
		ButtonContent("Create", ButtonPrimary, func() {
			ui.Text("Create")
		})
	}, 320, 200)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Create"); !ok {
		t.Errorf("content button lost its name: %+v", tt.AccessAll())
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
		Select(size, "Size", SelectMedium,
			func() string { return size.Get() },
			func() []SelectOption[string] {
				return []SelectOption[string]{{"Small", "Small"}, {"Medium", "Medium"}, {"Large", "Large"}}
			})
	}, 320, 200)
	if err := tt.Click("Size"); err != nil {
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

func TestSegmentButtonFollowsActive(t *testing.T) {
	active := ui.NewSignal("a")
	picked := ""
	tt := ui.NewTester(func() {
		SegmentButton("A", func() bool { return active.Get() == "a" }, func() { picked = "a" })
		SegmentButton("B", func() bool { return active.Get() == "b" }, func() { picked = "b" })
	}, 320, 200)
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	if picked != "b" {
		t.Errorf("picked = %q, want b", picked)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestBadgeShowsText(t *testing.T) {
	tt := ui.NewTester(func() {
		Badge("Ready", BadgeSuccess)
	}, 320, 200)
	if !tt.HasText("Ready") {
		t.Errorf("badge text missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked: %v", u)
	}
}

func TestSelectPopupMatchesTriggerWidth(t *testing.T) {
	sel := ui.NewSignal("All loaders")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Padding(20)).Children(func() {
			Select(sel, "Filter", SelectSmall,
				func() string { return sel.Get() },
				func() []SelectOption[string] {
					return []SelectOption[string]{
						{"All loaders", "All loaders"},
						{"Vanilla", "Vanilla"},
					}
				}).Trigger.Style(s.Width(164))
		})
	}, 500, 300)
	tt.Frame()
	trigger, ok := tt.Find("Filter")
	if !ok {
		t.Fatalf("trigger not found; texts %q", tt.Texts())
	}
	if err := tt.Click("Filter"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Vanilla"); !ok {
		t.Fatalf("popup item not found; texts %q", tt.Texts())
	}
	var panelW float64
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleList || info.Role == ui.RoleListBox {
			panelW = float64(info.Bounds.W)
		}
	}
	if panelW < float64(trigger.W)-1 {
		t.Fatalf("popup width %.0f narrower than trigger %.0f", panelW, trigger.W)
	}
}
