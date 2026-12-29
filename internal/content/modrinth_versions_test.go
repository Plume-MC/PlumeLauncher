package content

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestVersionsFiltersByGameVersionLoaderAndStatus(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/project/abc/version" {
			t.Errorf("path = %q", r.URL.Path)
		}
		var loaders []string
		if err := json.Unmarshal([]byte(r.URL.Query().Get("loaders")), &loaders); err != nil {
			t.Fatalf("loaders param: %v", err)
		}
		if len(loaders) != 1 || loaders[0] != "fabric" {
			t.Errorf("loaders = %v, want [fabric]", loaders)
		}
		w.Write([]byte(`[
			{"id":"ok","project_id":"abc","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"https://example.com/a.jar","hashes":{"sha1":"aaa"},"primary":true,"size":10,"filename":"a.jar"}]},
			{"id":"wrong-loader","project_id":"abc","version_number":"2.0","game_versions":["1.21.4"],"loaders":["quilt"],"status":"listed","files":[]},
			{"id":"wrong-mc","project_id":"abc","version_number":"3.0","game_versions":["1.20.1"],"loaders":["fabric"],"status":"listed","files":[]},
			{"id":"archived","project_id":"abc","version_number":"4.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"archived","files":[]}
		]`))
	})

	versions, err := client.Versions(context.Background(), "abc", "mod", "1.21.4", "fabric")
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(versions) != 1 || versions[0].ID != "ok" {
		t.Fatalf("versions = %+v, want only ok", versions)
	}
	if pf := versions[0].PrimaryFile(); pf == nil || pf.Filename != "a.jar" {
		t.Errorf("PrimaryFile = %+v", pf)
	}
}

func TestPrimaryFilePrefersPrimaryFlag(t *testing.T) {
	v := &Version{Files: []VersionFile{
		{Filename: "secondary.jar"},
		{Filename: "main.jar", Primary: true},
	}}
	if got := v.PrimaryFile(); got == nil || got.Filename != "main.jar" {
		t.Errorf("PrimaryFile = %+v, want main.jar", got)
	}
}

func TestGetVersionAndProject(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/v1":
			w.Write([]byte(`{"id":"v1","project_id":"p1","version_number":"2.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[]}`))
		case "/project/p1":
			w.Write([]byte(`{"id":"p1","slug":"demo","title":"Demo","project_type":"mod","downloads":42}`))
		default:
			http.NotFound(w, r)
		}
	})

	version, err := client.GetVersion(context.Background(), "v1")
	if err != nil || version.VersionNumber != "2.0" {
		t.Fatalf("GetVersion = %+v, %v", version, err)
	}
	project, err := client.GetProject(context.Background(), "p1")
	if err != nil || project.Title != "Demo" || project.Downloads != 42 {
		t.Fatalf("GetProject = %+v, %v", project, err)
	}
}
