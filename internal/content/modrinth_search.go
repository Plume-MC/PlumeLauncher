package content

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// SearchOptions controls one Modrinth search request. Kind is a local
// content kind ("mod", "resourcepack", "shaderpack", "datapack", "world")
// or "modpack". Server project types are never searched (client only).
type SearchOptions struct {
	Query     string
	Kind      string
	MCVersion string
	Loader    string
	Sort      string
	Limit     int
	Offset    int
	// World scopes datapack installed detection to one world; empty for
	// other kinds or when no world is selected.
	World string
}

func projectTypeForKind(kind string) (string, bool) {
	switch kind {
	case string(KindMod):
		return "mod", true
	case string(KindResourcePack):
		return "resourcepack", true
	case string(KindShaderPack):
		return "shader", true
	case string(KindDatapack):
		return "datapack", true
	case "modpack":
		return "modpack", true
	}
	return "", false
}

// modrinthLoadersFor maps an instance loader to the Modrinth category
// tags that apply to a content kind. Quilt loads Fabric mods, shaders
// are tagged iris/optifine/oculus, and resource packs/datapacks carry no
// loader tag at all.
func modrinthLoadersFor(kind, loader string) []string {
	l := strings.ToLower(strings.TrimSpace(loader))
	if l == "" || l == "vanilla" {
		return nil
	}
	switch kind {
	case "mod", "modpack":
		switch l {
		case "quilt":
			return []string{"quilt", "fabric"}
		case "legacyfabric", "legacy-fabric":
			return []string{"legacy-fabric", "fabric"}
		case "fabric", "forge", "neoforge":
			return []string{l}
		}
		return nil
	case "shader":
		return []string{"iris", "optifine", "oculus"}
	}
	return nil
}

// BuildSearchFacets builds the AND-of-OR facet groups for a search.
// Modrinth exposes loaders as "categories" tags (categories:fabric), so
// the loader group is one OR array inside the AND list.
func BuildSearchFacets(projectType, mcVersion, loader string) [][]string {
	facets := [][]string{{"project_type:" + projectType}}
	if mcVersion != "" {
		facets = append(facets, []string{"versions:" + mcVersion})
	}
	if loaders := modrinthLoadersFor(projectType, loader); len(loaders) > 0 {
		group := make([]string, 0, len(loaders))
		for _, l := range loaders {
			group = append(group, "categories:"+l)
		}
		facets = append(facets, group)
	}
	return facets
}

type modrinthSearchResponse struct {
	Hits      []SearchHit `json:"hits"`
	Limit     int         `json:"limit"`
	Offset    int         `json:"offset"`
	TotalHits int         `json:"total_hits"`
}

// Search runs one Modrinth search and drops any hit whose project type
// does not match the requested client type.
func (c *ModrinthClient) Search(ctx context.Context, opts SearchOptions) ([]SearchHit, error) {
	hits, _, err := c.SearchWithTotal(ctx, opts)
	return hits, err
}

// SearchWithTotal is Search plus the API's total_hits count, used for
// page navigation.
func (c *ModrinthClient) SearchWithTotal(ctx context.Context, opts SearchOptions) ([]SearchHit, int, error) {
	projectType, ok := projectTypeForKind(opts.Kind)
	if !ok {
		return nil, 0, ErrValidation
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}

	facetsJSON, err := json.Marshal(BuildSearchFacets(projectType, opts.MCVersion, opts.Loader))
	if err != nil {
		return nil, 0, err
	}
	values := url.Values{}
	values.Set("limit", strconv.Itoa(limit))
	values.Set("offset", strconv.Itoa(offset))
	values.Set("facets", string(facetsJSON))
	if opts.Query != "" {
		values.Set("query", opts.Query)
	}
	switch opts.Sort {
	case "downloads", "follows", "newest", "updated":
		values.Set("index", opts.Sort)
	}

	var resp modrinthSearchResponse
	if err := c.getJSON(ctx, c.endpoint("/search?"+values.Encode()), &resp); err != nil {
		return nil, 0, err
	}
	// Do not re-filter by project_type here: Modrinth's search hits report
	// datapack projects as "mod" even when the project_type:datapack facet
	// selects them, so a second client-side check would drop them all.
	hits := make([]SearchHit, 0, len(resp.Hits))
	hits = append(hits, resp.Hits...)
	return hits, resp.TotalHits, nil
}

// SearchModrinth searches through the manager's Modrinth client.
func (m *Manager) SearchModrinth(ctx context.Context, opts SearchOptions) ([]SearchHit, error) {
	return m.modrinth().Search(ctx, opts)
}

// SearchModrinthWithTotal searches and reports the total hit count.
func (m *Manager) SearchModrinthWithTotal(ctx context.Context, opts SearchOptions) ([]SearchHit, int, error) {
	return m.modrinth().SearchWithTotal(ctx, opts)
}
