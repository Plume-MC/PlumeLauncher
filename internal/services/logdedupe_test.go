package services

import "testing"

func TestLogDeduperCollapsesRepeatedStackTrace(t *testing.T) {
	d := newLogDeduper(64)
	first := []string{
		"\x1b[m\x1b[33m[01Jan2027 04:25:02.429] [Render thread/ERROR] [ForgeGui/]: Error rendering overlay",
		"java.lang.NullPointerException: null",
		"\tat java.util.Objects.requireNonNull(Objects.java:220) ~[?:?]",
	}
	for _, line := range first {
		if !d.allow(line) {
			t.Fatalf("first occurrence suppressed: %q", line)
		}
	}
	second := []string{
		"\x1b[m\x1b[33m[01Jan2027 04:25:02.492] [Render thread/ERROR] [ForgeGui/]: Error rendering overlay",
		"java.lang.NullPointerException: null",
		"\tat java.util.Objects.requireNonNull(Objects.java:220) ~[?:?]",
	}
	for _, line := range second {
		if d.allow(line) {
			t.Fatalf("repeated line leaked: %q", line)
		}
	}
	if !d.allow("[01Jan2027 04:25:03.000] [Render thread/INFO] [Minecraft/]: Stopping!") {
		t.Fatal("new line must pass")
	}
}

func TestLogDeduperEvictsOldKeys(t *testing.T) {
	d := newLogDeduper(2)
	if !d.allow("a") || !d.allow("b") {
		t.Fatal("first keys must pass")
	}
	if d.allow("a") {
		t.Fatal("duplicate within window must drop")
	}
	if !d.allow("c") {
		t.Fatal("new key must pass")
	}
	if !d.allow("a") {
		t.Fatal("evicted key must pass again")
	}
}
