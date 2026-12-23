package library

import (
	"fmt"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func manyInstances(n int) *appmodel.App {
	a := appmodel.NewApp()
	list := make([]instances.Instance, 0, n)
	for i := 0; i < n; i++ {
		list = append(list, instances.Instance{
			ID:        fmt.Sprintf("i-%04d", i),
			Name:      fmt.Sprintf("Instance %04d", i),
			MCVersion: "1.21.4",
			Loader:    instances.LoaderFabric,
			State:     instances.StateReady,
			CreatedAt: time.Date(2026, 1, 1, 0, 0, i, 0, time.UTC),
		})
	}
	a.SetInstances(list)
	return a
}

// The shelf grid must mount only the rows in view: 500 instances should cost
// roughly what 20 cost, not make a card per instance.
func TestHomeGridVirtualizesShelf(t *testing.T) {
	small := manyInstances(20)
	big := manyInstances(500)
	ttSmall := ui.NewTester(func() { View(small) }, 1600, 900)
	ttSmall.Frame()
	ttBig := ui.NewTester(func() { View(big) }, 1600, 900)
	ttBig.Frame()
	ds, db := ttSmall.Stats(), ttBig.Stats()
	t.Logf("small Made=%d Bindings=%d Measured=%d Painted=%d", ds.Made, ds.Bindings, ds.Measured, ds.Painted)
	t.Logf("big   Made=%d Bindings=%d Measured=%d Painted=%d", db.Made, db.Bindings, db.Measured, db.Painted)
	if db.Made-ds.Made > 600 {
		t.Errorf("500 instances mounted %d more nodes than 20; shelf is not virtualized", db.Made-ds.Made)
	}
	if db.Measured > 2500 {
		t.Errorf("500 instances measured %d nodes; expected only visible rows", db.Measured)
	}
	for _, mid := range []string{"Instance 0250", "Instance 0100"} {
		if ttBig.HasText(mid) {
			t.Errorf("%q is mid-list and should not be mounted off-screen", mid)
		}
	}
	if u := ttBig.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
