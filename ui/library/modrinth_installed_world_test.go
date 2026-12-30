package library

import (
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"
)

func TestModrinthDetailSignatureTracksInstalledVersion(t *testing.T) {
	st := appmodel.ModrinthState{
		Kind:       "datapack",
		SelectedID: "proj-x",
		World:      "hamba_penat",
		Results:    []content.SearchHit{{ProjectID: "proj-x", Installed: true, InstalledVersionID: "v1"}},
	}
	a := modrinthDetailSignature(st)
	st.Results[0].Installed = false
	st.Results[0].InstalledVersionID = ""
	if b := modrinthDetailSignature(st); a == b {
		t.Fatal("detail signature must change when installed status changes for the selected project")
	}
}
