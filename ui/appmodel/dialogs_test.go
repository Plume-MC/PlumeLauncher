package appmodel

import (
	"testing"

	"plumelauncher/internal/instances"
)

func TestCreateCanSubmitRules(t *testing.T) {
	ok := CreateCanSubmit(CreateState{Name: "A", Loader: "vanilla", Version: "1.21"})
	if !ok {
		t.Fatal("vanilla with name+version must submit")
	}
	if CreateCanSubmit(CreateState{Name: " ", Loader: "vanilla", Version: "1.21"}) {
		t.Fatal("blank name must not submit")
	}
	if CreateCanSubmit(CreateState{Name: "A", Loader: "fabric", Version: "1.21"}) {
		t.Fatal("fabric without loader version must not submit")
	}
	if !CreateCanSubmit(CreateState{Name: "A", Loader: "fabric", Version: "1.21", LoaderVersion: "0.16"}) {
		t.Fatal("fabric with loader version must submit")
	}
	if CreateCanSubmit(CreateState{Name: "A", Loader: "fabric", Version: "1.21", LoaderVersion: "0.16", LoadingLoaders: true}) {
		t.Fatal("loading must block submit")
	}
}

func TestDetailDraftRoundTripAndDirty(t *testing.T) {
	base := instances.Settings{}
	if DetailDirty(DetailState{Draft: settingsToDraft(base), Saved: settingsToDraft(base)}) {
		t.Fatal("fresh draft must be clean")
	}
	d := settingsToDraft(base)
	d.MinRamMB = "1024"
	d.MaxRamMB = "4096"
	d.WrapperCommand = "  "
	s := draftToSettings(d)
	if s.MinRamMB == nil || *s.MinRamMB != 1024 || s.MaxRamMB == nil || *s.MaxRamMB != 4096 {
		t.Fatalf("ram roundtrip: %+v", s)
	}
	if s.WrapperCommand != nil {
		t.Fatal("blank wrapper must be nil")
	}
	if !DetailDirty(DetailState{Draft: d, Saved: settingsToDraft(base)}) {
		t.Fatal("draft with ram change must be dirty")
	}
}

func TestOpenDetailSetsRenameDraft(t *testing.T) {
	a := NewApp()
	a.OpenDetail(instances.Instance{ID: "i1", Name: "Mantap", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateReady})
	d := a.Detail.Peek()
	if !d.Open || d.ID != "i1" || d.RenameDraft != "Mantap" || d.Loader != "fabric" {
		t.Fatalf("detail = %+v", d)
	}
	a.CloseDetail()
	if a.Detail.Peek().Open {
		t.Fatal("close must hide")
	}
}
