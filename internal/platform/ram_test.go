package platform

import "testing"

func TestParseMemTotalMB(t *testing.T) {
	mb, ok := parseMemTotalMB("MemTotal:       32768000 kB\nMemFree: 1 kB\n")
	if !ok || mb != 32000 {
		t.Fatalf("parse = %d,%v want 32000,true", mb, ok)
	}
	if _, ok := parseMemTotalMB("MemFree: 1 kB\n"); ok {
		t.Fatal("missing MemTotal must not parse")
	}
	if _, ok := parseMemTotalMB("nonsense"); ok {
		t.Fatal("garbage must not parse")
	}
}

func TestRAMCapFor(t *testing.T) {
	cases := []struct {
		total uint64
		ok    bool
		want  uint64
	}{
		{32000, true, 32000},
		{128 * 1024, true, 65536},
		{512, true, 16384},
		{0, false, 16384},
		{1024, true, 1024},
	}
	for _, c := range cases {
		if got := RAMCapFor(c.total, c.ok); got != c.want {
			t.Errorf("RAMCapFor(%d,%v) = %d want %d", c.total, c.ok, got, c.want)
		}
	}
}

func TestRAMCapLive(t *testing.T) {
	if RAMCapMB() == 0 {
		t.Fatal("live RAM cap must be positive")
	}
}
