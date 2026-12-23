package services

import (
	"testing"

	"plumelauncher/internal/java"
)

// A configured newer Java must yield to an exact-major install when one
// exists (e.g. managed Java 8 for MC 1.10.2), but stay in use otherwise:
// the requirement is a minimum, never a lock.
func TestPreferExactJavaPath(t *testing.T) {
	j8 := java.JavaInfo{Path: "/j8/bin/java", Version: "1.8.0_514", Major: 8}
	j17 := java.JavaInfo{Path: "/j17/bin/java", Version: "17.0.9", Major: 17}
	j21 := java.JavaInfo{Path: "/j21/bin/java", Version: "21.0.5", Major: 21}
	j25 := java.JavaInfo{Path: "/j25/bin/java", Version: "25.0.1", Major: 25}

	if got := preferExactJavaPath(j21, "1.10.2", []java.JavaInfo{j21, j8}); got != j8.Path {
		t.Fatalf("exact Java 8 must win over configured 21, got %q", got)
	}
	if got := preferExactJavaPath(j25, "1.10.2", []java.JavaInfo{j25}); got != j25.Path {
		t.Fatalf("no exact install: configured newer Java stays (minimum), got %q", got)
	}
	if got := preferExactJavaPath(j25, "1.20.1", []java.JavaInfo{j25, j17}); got != j17.Path {
		t.Fatalf("exact Java 17 must win over configured 25, got %q", got)
	}
	if got := preferExactJavaPath(j21, "1.20.5", []java.JavaInfo{j21, j17}); got != j21.Path {
		t.Fatalf("configured exact major stays untouched, got %q", got)
	}
}
