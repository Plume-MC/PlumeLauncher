package library

import (
	"fmt"
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestVersionPopupIsCappedAndScrolls(t *testing.T) {
	a := appmodel.NewApp()
	versions := make([]string, 80)
	for i := range versions {
		versions[i] = fmt.Sprintf("1.%d.0", i)
	}
	a.CreateOpen.Set(true)
	a.Create.Set(appmodel.CreateState{Open: true, Loader: "vanilla", Versions: versions, Version: versions[0]})
	tt := ui.NewTester(func() { View(a) }, 1024, 640)
	if err := tt.Click("Minecraft version"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("1.0.0"); !ok {
		t.Fatalf("first option should be visible")
	}
	// The popup is capped at 280px and scrolls: the far-last option is laid
	// out below the fold and must not be clickable without scrolling.
	if err := tt.Click("1.79.0"); err == nil {
		t.Errorf("popup is not capped: far-last option was clickable")
	}
	if err := tt.Click("1.0.0"); err != nil {
		t.Errorf("first option should be clickable: %v", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
