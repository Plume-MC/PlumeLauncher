package content

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func depVersionJSON(host, id, project, fileName, body, deps string) string {
	sha512want, sha1want := hashHexes([]byte(body))
	return `{"id":"` + id + `","project_id":"` + project + `","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed",` +
		`"files":[{"url":"http://` + host + `/files/` + fileName + `","filename":"` + fileName + `","primary":true,"size":` + itoa(len(body)) +
		`,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}],"dependencies":` + deps + `}`
}

func TestResolveAndInstallDependencies(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	versions := map[string]string{
		"root":    depVersionJSON("", "root", "root-proj", "root.jar", "root-bytes", `[{"version_id":"v-dep","dependency_type":"required"},{"project_id":"latest-proj","dependency_type":"required"},{"project_id":"opt-proj","dependency_type":"optional"}]`),
		"v-dep":   depVersionJSON("", "v-dep", "dep-proj", "dep.jar", "dep-bytes", `[{"version_id":"v-cycle","dependency_type":"required"}]`),
		"v-cycle": depVersionJSON("", "v-cycle", "cycle-proj", "cycle.jar", "cycle-bytes", `[{"version_id":"v-dep","dependency_type":"required"}]`),
	}
	// Host placeholder is filled per-request below via a second pass:
	// rebuild bodies with the request host inside the handler by
	// replacing the token.
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		fix := func(s string) string {
			out := ""
			for i := 0; i < len(s); {
				if i+1 < len(s) && s[i] == '{' && s[i+1] == '}' {
					out += r.Host
					i += 2
					continue
				}
				out += string(s[i])
				i++
			}
			return out
		}
		_ = fix
		switch r.URL.Path {
		case "/version/root":
			w.Write([]byte(depVersionJSON(r.Host, "root", "root-proj", "root.jar", "root-bytes", `[{"version_id":"v-dep","dependency_type":"required"},{"project_id":"latest-proj","dependency_type":"required"},{"project_id":"opt-proj","dependency_type":"optional"}]`)))
		case "/version/v-dep":
			w.Write([]byte(depVersionJSON(r.Host, "v-dep", "dep-proj", "dep.jar", "dep-bytes", `[{"version_id":"v-cycle","dependency_type":"required"}]`)))
		case "/version/v-cycle":
			w.Write([]byte(depVersionJSON(r.Host, "v-cycle", "cycle-proj", "cycle.jar", "cycle-bytes", `[{"version_id":"v-dep","dependency_type":"required"}]`)))
		case "/version/v-latest":
			w.Write([]byte(depVersionJSON(r.Host, "v-latest", "latest-proj", "latest.jar", "latest-bytes", `[]`)))
		case "/project/latest-proj/version":
			w.Write([]byte(`[` + depVersionJSON(r.Host, "v-latest", "latest-proj", "latest.jar", "latest-bytes", `[]`) + `]`))
		case "/project/dep-proj":
			w.Write([]byte(`{"id":"dep-proj","slug":"dep","title":"Dep Mod","project_type":"mod"}`))
		case "/project/cycle-proj":
			w.Write([]byte(`{"id":"cycle-proj","slug":"cycle","title":"Cycle Mod","project_type":"mod"}`))
		case "/project/latest-proj":
			w.Write([]byte(`{"id":"latest-proj","slug":"latest","title":"Latest Mod","project_type":"mod"}`))
		case "/project/opt-proj":
			w.Write([]byte(`{"id":"opt-proj","slug":"opt","title":"Optional Mod","project_type":"mod"}`))
		case "/project/root-proj":
			w.Write([]byte(`{"id":"root-proj","slug":"root","title":"Root Mod","project_type":"mod"}`))
		case "/files/root.jar":
			w.Write([]byte("root-bytes"))
		case "/files/dep.jar":
			w.Write([]byte("dep-bytes"))
		case "/files/cycle.jar":
			w.Write([]byte("cycle-bytes"))
		case "/files/latest.jar":
			w.Write([]byte("latest-bytes"))
		default:
			http.NotFound(w, r)
			_ = versions
		}
	})
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	record, err := mgr.InstallWithDependencies(context.Background(), id, InstallRequest{Kind: "mod", VersionID: "root"}, nil)
	if err != nil {
		t.Fatalf("InstallWithDependencies: %v", err)
	}
	if record.VersionID != "root" {
		t.Fatalf("record = %+v", record)
	}
	for _, want := range []string{"root.jar", "dep.jar", "cycle.jar", "latest.jar"} {
		if _, err := os.Stat(filepath.Join(gameDir, "mods", want)); err != nil {
			t.Errorf("expected installed %s: %v", want, err)
		}
	}
	// Optional dependency must not be installed.
	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.ProjectID == "opt-proj" {
			t.Errorf("optional dependency was installed: %+v", e)
		}
	}
	records, err := mgr.InstalledRecords(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("sidecar records = %+v, want 4 (root + 3 required)", records)
	}
}
