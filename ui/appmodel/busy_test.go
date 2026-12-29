package appmodel

import (
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/runtimes"
	"plumelauncher/internal/services"
)

func TestHasBusyWork(t *testing.T) {
	a := NewApp()
	if a.HasBusyWork() {
		t.Fatal("fresh app must report no busy work")
	}
	a.Home = &services.HomeService{Registry: instances.NewRegistry()}
	if a.HasBusyWork() {
		t.Fatal("idle registry must report no busy work")
	}
	if _, err := a.Home.Registry.Start("inst-1", instances.OpDownload); err != nil {
		t.Fatal(err)
	}
	if !a.HasBusyWork() {
		t.Fatal("running registry op must count as busy work")
	}
	a.Home.Registry.Complete("inst-1")
	if a.HasBusyWork() {
		t.Fatal("completed op must not count as busy work")
	}
	a.System = &services.SystemService{JavaDL: runtimes.NewJavaDownloader(t.TempDir())}
	if a.HasBusyWork() {
		t.Fatal("idle Java downloader must report no busy work")
	}
}

func TestHasBusyWorkIncludesContentOps(t *testing.T) {
	a := NewApp()
	if a.HasBusyWork() {
		t.Fatal("fresh app must not report busy work")
	}
	a.Content.Update(func(v ContentState) ContentState { v.Busy = true; return v })
	if !a.HasBusyWork() {
		t.Fatal("content busy must count as busy work")
	}
	a.Content.Update(func(v ContentState) ContentState { v.Busy = false; return v })
	if a.HasBusyWork() {
		t.Fatal("cleared content busy must not count")
	}
}
