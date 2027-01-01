package services

import (
	"testing"

	"plumelauncher/internal/instances"
)

func TestParseLoaderAcceptsNewLoaders(t *testing.T) {
	cases := map[string]instances.LoaderType{
		"forge":        instances.LoaderForge,
		"neoforge":     instances.LoaderNeoForge,
		"legacyfabric": instances.LoaderLegacyFabric,
	}
	for raw, want := range cases {
		got, err := parseLoader(raw)
		if err != nil || got != want {
			t.Errorf("parseLoader(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	if _, err := parseLoader("bogus"); err == nil {
		t.Error("parseLoader(bogus) must fail")
	}
}
