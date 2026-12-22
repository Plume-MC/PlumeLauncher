package renderer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mode, err := Load(dir)
	if err != nil || mode != Auto {
		t.Fatalf("missing file: %v %v", mode, err)
	}
	if err := Save(dir, GPU); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "renderer.json"))
	if string(data) != `{"mode":"gpu"}` {
		t.Fatalf("file = %s", data)
	}
	mode, err = Load(dir)
	if err != nil || mode != GPU {
		t.Fatalf("load gpu: %v %v", mode, err)
	}
	if err := Save(dir, CPU); err != nil {
		t.Fatal(err)
	}
	mode, _ = Load(dir)
	if mode != CPU {
		t.Fatalf("load cpu: %v", mode)
	}
}

func TestLoadMalformed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "renderer.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("malformed must error")
	}
	if err := os.WriteFile(filepath.Join(dir, "renderer.json"), []byte(`{"x":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("missing mode field must error")
	}
}

func TestResolveEnvWins(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, GPU); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PLUME_RENDERER", "cpu")
	if got := Resolve(dir); got != CPU {
		t.Fatalf("env cpu must win, got %v", got)
	}
	t.Setenv("PLUME_RENDERER", "bogus")
	if got := Resolve(dir); got != GPU {
		t.Fatalf("invalid env must fall through to file gpu, got %v", got)
	}
}

func TestApplyRespectsExistingEnv(t *testing.T) {
	orig, had := os.LookupEnv("MYGO_GPU")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("MYGO_GPU", orig)
		} else {
			_ = os.Unsetenv("MYGO_GPU")
		}
	})
	_ = os.Unsetenv("MYGO_GPU")
	Apply(CPU)
	if got := os.Getenv("MYGO_GPU"); got != "0" {
		t.Fatalf("cpu apply = %q want 0", got)
	}
	_ = os.Setenv("MYGO_GPU", "1")
	Apply(CPU)
	if got := os.Getenv("MYGO_GPU"); got != "1" {
		t.Fatalf("existing MYGO_GPU must win, got %q", got)
	}
}
