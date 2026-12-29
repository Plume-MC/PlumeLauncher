package content

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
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
	case string(KindWorld):
		return "world", true
	case "modpack":
		return "modpack", true
	}
	return "", false
}

// BuildSearchFacets builds the AND-of-OR facet groups for a search.
// Modrinth exposes loaders as "categories" tags (categories:fabric), and
// only mods and modpacks carry them; adding the facet to resource packs,
// shaders, or datapacks filters almost everything out.
func BuildSearchFacets(projectType, mcVersion, loader string) [][]string {
	facets := [][]string{{"project_type:" + projectType}}
	if mcVersion != "" {
		facets = append(facets, []string{"versions:" + mcVersion})
	}
	if loader != "" && loader != "vanilla" && (projectType == "mod" || projectType == "modpack") {
		facets = append(facets, []string{"categories:" + loader})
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
	hits := make([]SearchHit, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		if hit.ProjectType != "" && hit.ProjectType != projectType {
			continue
		}
		hits = append(hits, hit)
	}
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
