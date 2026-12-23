//go:build linux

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
