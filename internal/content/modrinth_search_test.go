package content

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestBuildSearchFacets(t *testing.T) {
	got := BuildSearchFacets("mod", "1.21.4", "fabric")
	want := [][]string{
		{"project_type:mod"},
		{"versions:1.21.4"},
		{"categories:fabric"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("facets = %v, want %v", got, want)
	}

	// Quilt loads Fabric mods too: one OR group with both categories.
	got = BuildSearchFacets("mod", "1.21.4", "quilt")
	want = [][]string{
		{"project_type:mod"},
		{"versions:1.21.4"},
		{"categories:quilt", "categories:fabric"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("quilt facets = %v, want %v", got, want)
	}

	// Shaders are tagged by renderer, not by instance loader.
	got = BuildSearchFacets("shader", "1.21.4", "fabric")
	want = [][]string{
		{"project_type:shader"},
		{"versions:1.21.4"},
		{"categories:iris", "categories:optifine", "categories:oculus"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("shader facets = %v, want %v", got, want)
	}

	got = BuildSearchFacets("shader", "1.21.4", "vanilla")
	if len(got) != 2 {
		t.Errorf("vanilla facets = %v, want no loader facet", got)
	}
	for _, kind := range []string{"resourcepack", "datapack", "world"} {
		got = BuildSearchFacets(kind, "1.21.4", "fabric")
		if len(got) != 2 {
			t.Errorf("%s facets = %v, want no loader facet", kind, got)
		}
	}
}

func TestSearchSendsFacetsAndFiltersServerTypes(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("path = %q, want /search", r.URL.Path)
		}
		var facets [][]string
		if err := json.Unmarshal([]byte(r.URL.Query().Get("facets")), &facets); err != nil {
			t.Fatalf("facets param: %v (%q)", err, r.URL.Query().Get("facets"))
		}
		want := [][]string{{"project_type:mod"}, {"versions:1.21.4"}, {"categories:fabric"}}
		if !reflect.DeepEqual(facets, want) {
			t.Errorf("facets = %v, want %v", facets, want)
		}
		w.Write([]byte(`{"hits":[
			{"project_id":"good","slug":"good","title":"Good","project_type":"mod","downloads":10},
			{"project_id":"srv","slug":"srv","title":"Server","project_type":"server","downloads":99}
		],"limit":20,"offset":0,"total_hits":2}`))
	})

	hits, err := client.Search(context.Background(), SearchOptions{
		Kind: "mod", MCVersion: "1.21.4", Loader: "fabric",
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 || hits[0].ProjectID != "good" {
		t.Fatalf("hits = %+v, want only the mod hit", hits)
	}
}

func TestSearchRejectsServerKind(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {})
	if _, err := client.Search(context.Background(), SearchOptions{Kind: "server"}); err == nil {
		t.Fatal("server kind must be rejected (client only)")
	}
}
