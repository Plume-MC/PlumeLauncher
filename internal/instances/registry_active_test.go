package instances

import "testing"

func TestRegistryHasActiveAndCancelAll(t *testing.T) {
	r := NewRegistry()
	if r.HasActive() {
		t.Fatal("fresh registry must have no active work")
	}
	_, err := r.Start("inst-1", OpDownload)
	if err != nil {
		t.Fatal(err)
	}
	if !r.HasActive() {
		t.Fatal("running op must count as active")
	}
	r.Complete("inst-1")
	if r.HasActive() {
		t.Fatal("completed op must not count as active")
	}
	op2, err := r.Start("inst-1", OpDownload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Start("inst-2", OpLaunch); err != nil {
		t.Fatal(err)
	}
	r.CancelAll()
	if r.HasActive() {
		t.Fatal("CancelAll must leave no active work")
	}
	if op2.CancelContext.Err() == nil {
		t.Fatal("CancelAll must cancel running op contexts")
	}
	got := r.Get("inst-2")
	if got == nil || got.Status != OpStatusCancelled {
		t.Fatalf("inst-2 status = %+v, want cancelled", got)
	}
}
