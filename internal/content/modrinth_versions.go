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
// Minecraft version and loader. Loader matching uses the same per-kind
// category mapping as search (shaders: iris/optifine/oculus, Quilt:
// quilt + fabric, resource packs/datapacks: no loader filter).
func (c *ModrinthClient) Versions(ctx context.Context, projectID, kind, mcVersion, loader string) ([]Version, error) {
	if projectID == "" {
		return nil, ErrValidation
	}
	projectType, ok := projectTypeForKind(kind)
	if !ok {
		return nil, ErrValidation
	}
	allowedLoaders := modrinthLoadersFor(projectType, loader)
	// Datapack projects also publish mod-loader jars with the same version
	// number; only versions tagged as datapack are real datapack zips.
	if projectType == "datapack" {
		allowedLoaders = []string{"datapack"}
	}
	values := url.Values{}
	if mcVersion != "" {
		raw, _ := json.Marshal([]string{mcVersion})
		values.Set("game_versions", string(raw))
	}
	if len(allowedLoaders) > 0 {
		raw, _ := json.Marshal(allowedLoaders)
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

	filtered := make([]Version, 0, len(versions))
	for _, v := range versions {
		if v.Status != "" && v.Status != "listed" {
			continue
		}
		if mcVersion != "" && len(v.GameVersions) > 0 && !containsString(v.GameVersions, mcVersion) {
			continue
		}
		if projectType == "datapack" {
			if !anyLoaderMatch(v.Loaders, allowedLoaders) {
				continue
			}
		} else if len(allowedLoaders) > 0 && len(v.Loaders) > 0 && !anyLoaderMatch(v.Loaders, allowedLoaders) {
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

// anyLoaderMatch reports whether any version loader is in the allowed set.
func anyLoaderMatch(versionLoaders, allowed []string) bool {
	for _, vl := range versionLoaders {
		norm := strings.ToLower(strings.TrimSpace(vl))
		if containsString(allowed, norm) {
			return true
		}
	}
	return false
}

// ModrinthVersions lists compatible versions through the manager's client.
func (m *Manager) ModrinthVersions(ctx context.Context, projectID, kind, mcVersion, loader string) ([]Version, error) {
	return m.modrinth().Versions(ctx, projectID, kind, mcVersion, loader)
}

// ModrinthVersion fetches one version through the manager's client.
func (m *Manager) ModrinthVersion(ctx context.Context, versionID string) (*Version, error) {
	return m.modrinth().GetVersion(ctx, versionID)
}

// ModrinthProject fetches one project through the manager's client.
func (m *Manager) ModrinthProject(ctx context.Context, projectID string) (*Project, error) {
	return m.modrinth().GetProject(ctx, projectID)
}
