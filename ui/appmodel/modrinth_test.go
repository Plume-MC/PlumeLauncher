package appmodel

import (
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

func TestModrinthBrowserSearchSelectInstall(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Browser Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := filepath.Join(instDir, ".minecraft")

	payload := []byte("x-bytes")
	s1 := sha1.Sum(payload)
	s5 := sha512.Sum512(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Write([]byte(`{"hits":[{"project_id":"proj-x","slug":"x","title":"X Mod","project_type":"mod","downloads":10}],"total_hits":1}`))
		case "/version_files":
			w.Write([]byte(`{}`))
		case "/project/proj-x/version":
			w.Write([]byte(`[{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[]}]`))
		case "/version/v1":
			w.Write([]byte(`{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/x.jar","filename":"x.jar","primary":true,"size":7,"hashes":{"sha1":"` + hex.EncodeToString(s1[:]) + `","sha512":"` + hex.EncodeToString(s5[:]) + `"}}],"dependencies":[]}`))
		case "/files/x.jar":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	svc := services.NewContentService(dataRoot, mgr)
	svc.Content.ModrinthClient = content.NewModrinthClientWithBaseURL(srv.URL)
	svc.Content.ValidateURL = func(string) error { return nil }

	a := NewApp()
	a.ContentSvc = svc
	a.OpenDetail(*inst)
	a.OpenModrinthBrowser("mod")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := a.Modrinth.Peek()
		if len(st.Results) == 1 && st.SelectedVersionID == "v1" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	st := a.Modrinth.Peek()
	if len(st.Results) != 1 || st.SelectedVersionID != "v1" {
		t.Fatalf("browser state = %+v", st)
	}

	a.InstallSelectedModrinth()
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(gameDir, "mods", "x.jar")); err == nil && !a.Modrinth.Peek().Installing {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("install did not complete: state=%+v", a.Modrinth.Peek())
}

func TestModrinthPageNavigation(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Paging Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}

	hitsJSON := func(from, count int) string {
		out := `{"hits":[`
		for i := 0; i < count; i++ {
			if i > 0 {
				out += ","
			}
			id := fmt.Sprintf("p%d", from+i)
			out += `{"project_id":"` + id + `","slug":"` + id + `","title":"` + id + `","project_type":"mod","downloads":1}`
		}
		out += `],"total_hits":26}`
		return out
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
			if limit != 25 {
				t.Errorf("limit = %d, want 25", limit)
			}
			if offset == 0 {
				w.Write([]byte(hitsJSON(1, 25)))
				return
			}
			if offset == 25 {
				w.Write([]byte(hitsJSON(26, 1)))
				return
			}
			t.Errorf("unexpected offset %d", offset)
		case "/version_files":
			w.Write([]byte(`{}`))
		default:
			if strings.HasPrefix(r.URL.Path, "/project/") && strings.HasSuffix(r.URL.Path, "/version") {
				w.Write([]byte(`[]`))
				return
			}
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	svc := services.NewContentService(dataRoot, mgr)
	svc.Content.ModrinthClient = content.NewModrinthClientWithBaseURL(srv.URL)
	svc.Content.ValidateURL = func(string) error { return nil }

	a := NewApp()
	a.ContentSvc = svc
	a.OpenDetail(*inst)
	a.OpenModrinthBrowser("mod")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := a.Modrinth.Peek()
		if len(st.Results) == 25 && !st.Loading && st.Total == 26 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	st := a.Modrinth.Peek()
	if len(st.Results) != 25 || st.Page != 1 || st.Total != 26 {
		t.Fatalf("first page state len=%d page=%d total=%d", len(st.Results), st.Page, st.Total)
	}

	a.SetModrinthPage(2)
	for time.Now().Before(deadline) {
		st = a.Modrinth.Peek()
		if len(st.Results) == 1 && !st.Loading && st.Page == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(st.Results) != 1 || st.Results[0].ProjectID != "p26" {
		t.Fatalf("page 2 results len=%d, want p26 only", len(st.Results))
	}
	if st.Page != 2 || st.Total != 26 {
		t.Errorf("page=%d total=%d, want 2/26", st.Page, st.Total)
	}

	// Jumping past the last page clamps to the last page (2) and is a no-op.
	a.SetModrinthPage(99)
	if got := a.Modrinth.Peek().Page; got != 2 {
		t.Errorf("clamped page = %d, want 2", got)
	}
}

func TestCreateModrinthModeSearchesAndPrefillsName(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			if got := r.URL.Query().Get("facets"); !strings.Contains(got, "project_type:modpack") {
				t.Errorf("facets = %q, want modpack project type", got)
			}
			if got := r.URL.Query().Get("facets"); strings.Contains(got, "versions:") {
				t.Errorf("modpack search in Create must not be filtered by an instance version: %q", got)
			}
			w.Write([]byte(`{"hits":[{"project_id":"proj-pack","slug":"demo-pack","title":"Demo Pack","project_type":"modpack","downloads":10}],"total_hits":1}`))
		case "/project/proj-pack/version":
			if got := r.URL.Query().Get("game_versions"); got != "" {
				t.Errorf("game_versions = %q, want empty (any) without filter", got)
			}
			w.Write([]byte(`[{"id":"v1","project_id":"proj-pack","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[]}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	svc := services.NewContentService(dataRoot, mgr)
	svc.Content.ModrinthClient = content.NewModrinthClientWithBaseURL(srv.URL)
	svc.Content.ValidateURL = func(string) error { return nil }

	a := NewApp()
	a.ContentSvc = svc
	a.OpenCreate()
	a.SetCreateMode(CreateModeModrinth)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := a.Modrinth.Peek()
		if len(st.Results) == 1 && st.SelectedVersionID == "v1" && !st.Loading {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	st := a.Modrinth.Peek()
	if !st.ForCreate || st.Kind != "modpack" || len(st.Results) != 1 {
		t.Fatalf("create modrinth state = %+v", st)
	}
	if got := a.Create.Peek().Name; got != "Demo Pack" {
		t.Errorf("prefilled instance name = %q, want Demo Pack", got)
	}
}

func TestModrinthWebPIconsDecode(t *testing.T) {
	// 1x1 lossless WebP, the format Modrinth serves for most icons.
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ui.DecodeBitmap(data); err != nil {
		t.Fatalf("DecodeBitmap(webp): %v", err)
	}
}

func TestPackInstallStateSurvivesModalReopen(t *testing.T) {
	a := NewApp()
	a.PackInstall.Set(PackInstallState{Active: true, PackTitle: "Demo Pack", Version: "1.0", Done: 5, Total: 10})
	if !a.HasBusyWork() {
		t.Fatal("active pack install must count as busy work")
	}
	if a.ActivityCount() != 1 {
		t.Fatalf("ActivityCount = %d, want 1 while a modpack installs", a.ActivityCount())
	}

	// Closing and reopening the New Instance dialog must not reset the
	// pack install: it reopens in Modrinth mode with the state intact.
	a.OpenCreate()
	if a.Create.Peek().Mode != CreateModeModrinth {
		t.Fatalf("reopen mode = %q, want modrinth while a pack is installing", a.Create.Peek().Mode)
	}
	if p := a.PackInstall.Peek(); !p.Active || p.Done != 5 {
		t.Fatalf("pack install state lost on reopen: %+v", p)
	}

	a.CloseCreate()
	a.SetCreateMode(CreateModeManual)
	a.SetCreateMode(CreateModeModrinth)
	if p := a.PackInstall.Peek(); !p.Active || p.Total != 10 {
		t.Fatalf("pack install state lost after mode switches: %+v", p)
	}

	a.PackInstall.Update(func(p PackInstallState) PackInstallState { p.Active = false; return p })
	if a.HasBusyWork() {
		t.Fatal("finished pack install must not count as busy work")
	}
	if a.ActivityCount() != 0 {
		t.Fatalf("ActivityCount = %d, want 0 after finish", a.ActivityCount())
	}
}

func TestModrinthIconFetchIsCached(t *testing.T) {
	a := NewApp()
	if a.modrinthIcons == nil {
		t.Fatal("icon cache not initialised in NewApp")
	}
	// Pre-seed the cache: a known project's icon must come from the cache
	// without touching the service (nil service proves no fetch happens).
	png1x1 := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00,
		0x0A, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
	}
	bmp, err := ui.DecodeBitmap(png1x1)
	if err != nil {
		t.Fatal(err)
	}
	a.modrinthIcons["cached-proj"] = bmp
	icons := a.fetchModrinthIcons(context.Background(), nil, []content.SearchHit{{ProjectID: "cached-proj", IconURL: "https://cdn.modrinth.com/x.png"}})
	if icons["cached-proj"] != bmp {
		t.Fatal("expected cached icon without service fetch")
	}
}
