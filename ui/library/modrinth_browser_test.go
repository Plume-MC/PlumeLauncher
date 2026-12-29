package library

import (
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestModrinthBrowserDialogRendersResults(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind: "mod",
		Sort: appmodel.ModrinthSortRelevance,
		Results: []content.SearchHit{
			{ProjectID: "proj-x", Slug: "x", Title: "X Mod", ProjectType: "mod", Downloads: 1200, Description: "Does things"},
		},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Modrinth") || !tt.HasText("X Mod") {
		t.Fatalf("browser missing results, texts=%q", tt.Texts())
	}
	if !a.ModrinthOpen.Peek() {
		t.Fatal("dialog should start open")
	}
	if err := tt.Click("Shader packs"); err != nil {
		t.Fatalf("click Shader packs chip: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Modrinth.Peek().Kind != "shaderpack" {
		t.Fatalf("kind after chip = %q, want shaderpack", a.Modrinth.Peek().Kind)
	}
	if err := tt.Click("Close Modrinth browser"); err != nil {
		t.Fatalf("close click: %v texts=%q", err, tt.Texts())
	}
	if a.ModrinthOpen.Peek() {
		t.Fatal("dialog should be closed after close click")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
