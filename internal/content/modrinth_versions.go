package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// Versions returns a project's versions compatible with the requested
// Minecraft version and loader. Results are re-filtered defensively:
// only listed versions that match both dimensions survive.
func (c *ModrinthClient) Versions(ctx context.Context, projectID, mcVersion, loader string) ([]Version, error) {
	if projectID == "" {
		return nil, ErrValidation
	}
	values := url.Values{}
	if mcVersion != "" {
		raw, _ := json.Marshal([]string{mcVersion})
		values.Set("game_versions", string(raw))
	}
	if loader != "" && loader != "vanilla" {
		raw, _ := json.Marshal([]string{strings.ToLower(loader)})
		values.Set("loaders", string(raw))
	}

	rawURL := c.endpoint("/project/" + url.PathEscape(projectID) + "/version")
	if encoded := values.Encode(); encoded != "" {
		rawURL += "?" + encoded
	}
	var versions []Version
	if err := c.getJSON(ctx, rawURL, &versions); err != nil {
		return nil, err
	}

	wantLoader := strings.ToLower(loader)
	filtered := make([]Version, 0, len(versions))
	for _, v := range versions {
		if v.Status != "" && v.Status != "listed" {
			continue
		}
		if mcVersion != "" && len(v.GameVersions) > 0 && !containsString(v.GameVersions, mcVersion) {
			continue
		}
		if wantLoader != "" && wantLoader != "vanilla" && len(v.Loaders) > 0 && !containsString(v.Loaders, wantLoader) {
			continue
		}
		filtered = append(filtered, v)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Featured != filtered[j].Featured {
			return filtered[i].Featured
		}
		return filtered[i].DatePublished.After(filtered[j].DatePublished)
	})
	return filtered, nil
}

// GetVersion fetches one version by ID.
func (c *ModrinthClient) GetVersion(ctx context.Context, versionID string) (*Version, error) {
	if versionID == "" {
		return nil, ErrValidation
	}
	var version Version
	if err := c.getJSON(ctx, c.endpoint("/version/"+url.PathEscape(versionID)), &version); err != nil {
		return nil, err
	}
	if version.ID == "" {
		return nil, fmt.Errorf("%w: empty version response", ErrUpstream)
	}
	return &version, nil
}

// GetProject fetches one project by ID or slug.
func (c *ModrinthClient) GetProject(ctx context.Context, projectID string) (*Project, error) {
	if projectID == "" {
		return nil, ErrValidation
	}
	var project Project
	if err := c.getJSON(ctx, c.endpoint("/project/"+url.PathEscape(projectID)), &project); err != nil {
		return nil, err
	}
	if project.ID == "" {
		return nil, fmt.Errorf("%w: empty project response", ErrUpstream)
	}
	return &project, nil
}

// ModrinthVersions lists compatible versions through the manager's client.
func (m *Manager) ModrinthVersions(ctx context.Context, projectID, mcVersion, loader string) ([]Version, error) {
	return m.modrinth().Versions(ctx, projectID, mcVersion, loader)
}

// ModrinthVersion fetches one version through the manager's client.
func (m *Manager) ModrinthVersion(ctx context.Context, versionID string) (*Version, error) {
	return m.modrinth().GetVersion(ctx, versionID)
}

// ModrinthProject fetches one project through the manager's client.
func (m *Manager) ModrinthProject(ctx context.Context, projectID string) (*Project, error) {
	return m.modrinth().GetProject(ctx, projectID)
}
