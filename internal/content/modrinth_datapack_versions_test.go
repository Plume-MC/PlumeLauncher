package content

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestDatapackVersionsExcludeModVariants(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/project/terralith/version" {
			t.Errorf("path = %q", r.URL.Path)
		}
		var loaders []string
		if err := json.Unmarshal([]byte(r.URL.Query().Get("loaders")), &loaders); err != nil {
			t.Fatalf("loaders param: %v", err)
		}
		if len(loaders) != 1 || loaders[0] != "datapack" {
			t.Errorf("loaders = %v, want [datapack]", loaders)
		}
		w.Write([]byte(`[
			{"id":"mod-jar","project_id":"terralith","version_number":"2.5.4","game_versions":["1.20.1"],"loaders":["fabric","forge","neoforge","quilt"],"status":"listed","files":[{"url":"https://cdn.modrinth.com/Terralith_1.20.x_v2.5.4.jar","filename":"Terralith_1.20.x_v2.5.4.jar","primary":true,"size":10,"hashes":{"sha1":"aaa"}}]},
			{"id":"datapack-zip","project_id":"terralith","version_number":"2.5.4","game_versions":["1.20.1"],"loaders":["datapack"],"status":"listed","files":[{"url":"https://cdn.modrinth.com/Terralith_1.20_v2.5.4.zip","filename":"Terralith_1.20_v2.5.4.zip","primary":true,"size":10,"hashes":{"sha1":"bbb"}}]}
		]`))
	})
	versions, err := client.Versions(context.Background(), "terralith", "datapack", "1.20.1", "quilt")
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(versions) != 1 || versions[0].ID != "datapack-zip" {
		t.Fatalf("versions = %+v, want only datapack-zip", versions)
	}
	if pf := versions[0].PrimaryFile(); pf == nil || pf.Filename != "Terralith_1.20_v2.5.4.zip" {
		t.Fatalf("primary file = %+v", pf)
	}
}
