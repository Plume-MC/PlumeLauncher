package content

import (
	"context"
	"fmt"
)

// ResolvedDependency is one dependency of a Modrinth version after
// resolution to a concrete compatible version where applicable.
type ResolvedDependency struct {
	ProjectID      string `json:"projectId"`
	ProjectSlug    string `json:"projectSlug,omitempty"`
	ProjectTitle   string `json:"projectTitle,omitempty"`
	VersionID      string `json:"versionId,omitempty"`
	VersionNumber  string `json:"versionNumber,omitempty"`
	Kind           string `json:"kind,omitempty"`
	DependencyType string `json:"dependencyType"`
	FileName       string `json:"fileName,omitempty"`
	Installed      bool   `json:"installed"`
}

func kindForProjectType(projectType string) string {
	switch projectType {
	case "mod":
		return string(KindMod)
	case "resourcepack":
		return string(KindResourcePack)
	case "shader":
		return string(KindShaderPack)
	case "datapack":
		return string(KindDatapack)
	case "world":
		return string(KindWorld)
	case "modpack":
		return "modpack"
	}
	return ""
}

// ResolveDependencies expands the required dependency graph of root.
// Pinned version IDs are honored; unpinned dependencies resolve to the
// latest compatible version. Optional dependencies are listed without
// recursion. Cycles terminate via the visited set.
func (c *ModrinthClient) ResolveDependencies(ctx context.Context, root *Version, kind, mcVersion, loader string) ([]ResolvedDependency, error) {
	if root == nil {
		return nil, ErrValidation
	}
	visited := map[string]bool{root.ID: true}
	seenOptional := map[string]bool{}
	var out []ResolvedDependency
	queue := append([]Dependency(nil), root.Dependencies...)

	for head := 0; head < len(queue); head++ {
		dep := queue[head]
		isRequired := dep.DependencyType == "" || dep.DependencyType == "required"
		if !isRequired {
			// Optional: record once, never recurse or install.
			key := ""
			if dep.ProjectID != nil {
				key = *dep.ProjectID
			}
			if dep.VersionID != nil {
				key += "@" + *dep.VersionID
			}
			if key != "" && seenOptional[key] {
				continue
			}
			seenOptional[key] = true
			entry := ResolvedDependency{DependencyType: dep.DependencyType}
			if dep.ProjectID != nil {
				entry.ProjectID = *dep.ProjectID
				if project, err := c.GetProject(ctx, *dep.ProjectID); err == nil {
					entry.ProjectTitle = project.Title
					entry.ProjectSlug = project.Slug
					entry.Kind = kindForProjectType(project.ProjectType)
				}
			}
			if dep.VersionID != nil {
				entry.VersionID = *dep.VersionID
			}
			out = append(out, entry)
			continue
		}

		version, err := c.resolveDependencyVersion(ctx, dep, kind, mcVersion, loader)
		if err != nil {
			return nil, err
		}
		if visited[version.ID] {
			continue
		}
		visited[version.ID] = true

		entry := ResolvedDependency{
			ProjectID:      version.ProjectID,
			VersionID:      version.ID,
			VersionNumber:  version.VersionNumber,
			DependencyType: "required",
		}
		if project, err := c.GetProject(ctx, version.ProjectID); err == nil {
			entry.ProjectTitle = project.Title
			entry.ProjectSlug = project.Slug
			entry.Kind = kindForProjectType(project.ProjectType)
		}
		if pf := version.PrimaryFile(); pf != nil {
			entry.FileName = pf.Filename
		}
		out = append(out, entry)
		queue = append(queue, version.Dependencies...)
	}
	return out, nil
}

func (c *ModrinthClient) resolveDependencyVersion(ctx context.Context, dep Dependency, kind, mcVersion, loader string) (*Version, error) {
	if dep.VersionID != nil && *dep.VersionID != "" {
		return c.GetVersion(ctx, *dep.VersionID)
	}
	if dep.ProjectID == nil || *dep.ProjectID == "" {
		return nil, fmt.Errorf("%w: dependency without project or version", ErrValidation)
	}
	versions, err := c.Versions(ctx, *dep.ProjectID, kind, mcVersion, loader)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("%w: no compatible version for dependency %s", ErrValidation, *dep.ProjectID)
	}
	return &versions[0], nil
}

// InstallWithDependencies installs required dependencies first, then the
// requested version itself. Already-satisfied dependencies are skipped.
func (m *Manager) InstallWithDependencies(ctx context.Context, instanceID string, req InstallRequest, progress DownloadProgressFunc) (InstalledRecord, error) {
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return InstalledRecord{}, ErrNotFound
	}
	root, err := m.modrinth().GetVersion(ctx, req.VersionID)
	if err != nil {
		return InstalledRecord{}, err
	}
	deps, err := m.modrinth().ResolveDependencies(ctx, root, req.Kind, inst.MCVersion, string(inst.Loader))
	if err != nil {
		return InstalledRecord{}, err
	}

	for _, dep := range deps {
		if dep.DependencyType != "required" || dep.VersionID == "" {
			continue
		}
		var record InstalledRecord
		var ok bool
		if req.Kind == string(KindDatapack) {
			record, ok = m.FindInstalledByProjectInWorld(instanceID, dep.ProjectID, req.World)
		} else {
			record, ok = m.FindInstalledByProject(instanceID, dep.ProjectID)
		}
		if ok && record.VersionID == dep.VersionID {
			continue
		}
		kind := dep.Kind
		if kind == "" {
			kind = req.Kind
		}
		depReq := InstallRequest{
			Kind:       kind,
			VersionID:  dep.VersionID,
			World:      req.World,
			TargetName: dep.ProjectSlug,
		}
		if _, err := m.InstallModrinthVersion(ctx, instanceID, depReq, progress); err != nil {
			return InstalledRecord{}, err
		}
	}

	return m.InstallModrinthVersion(ctx, instanceID, req, progress)
}
