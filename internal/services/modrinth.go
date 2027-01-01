package services

import (
	"context"
	"errors"
	"plumelauncher/internal/content"
	"plumelauncher/internal/security"
)

// SearchModrinth searches Modrinth for the instance's Minecraft version
// and loader, marking hits already installed in the instance.
func (s *ContentService) SearchModrinth(ctx context.Context, instanceID string, opts content.SearchOptions) ([]content.SearchHit, error) {
	hits, _, err := s.SearchModrinthWithTotal(ctx, instanceID, opts)
	return hits, err
}

// SearchModrinthWithTotal is SearchModrinth plus the total hit count
// used for page navigation. Filters (MCVersion/Loader) are passed as-is:
// empty means "any". When instanceID is empty (modpack browsing from
// Create) no instance validation or installed enrichment runs.
func (s *ContentService) SearchModrinthWithTotal(ctx context.Context, instanceID string, opts content.SearchOptions) ([]content.SearchHit, int, error) {
	if instanceID != "" {
		if _, err := s.instance(instanceID); err != nil {
			return nil, 0, err
		}
	}
	hits, total, err := s.manager().SearchModrinthWithTotal(ctx, opts)
	if err != nil {
		return nil, 0, contentErr(err, "Unable to search Modrinth. Check your connection and try again.")
	}
	if instanceID != "" {
		s.enrichInstalled(ctx, instanceID, opts.Kind, opts.World, hits)
	}
	return hits, total, nil
}

// EnrichModrinthInstalled refreshes the Installed decoration on existing
// hits for a new datapack world without repeating the network search.
func (s *ContentService) EnrichModrinthInstalled(instanceID, kind, world string, hits []content.SearchHit) []content.SearchHit {
	if instanceID == "" {
		return hits
	}
	s.enrichInstalled(context.Background(), instanceID, kind, world, hits)
	return hits
}

func (s *ContentService) enrichInstalled(ctx context.Context, instanceID, kind, world string, hits []content.SearchHit) {
	records, _ := s.manager().InstalledRecords(instanceID)
	byProject := map[string]content.InstalledRecord{}
	for _, rec := range records {
		if kind == string(content.KindDatapack) {
			if rec.Kind != string(content.KindDatapack) || rec.World != world {
				continue
			}
		} else if rec.Kind == string(content.KindDatapack) {
			continue
		}
		byProject[rec.ProjectID] = rec
	}

	var byHash map[string]content.Version
	switch kind {
	case "mod", "resourcepack", "shaderpack":
		detected, err := s.manager().DetectInstalledByHash(ctx, instanceID, content.Kind(kind))
		if err == nil {
			byHash = detected
		}
	}

	for i := range hits {
		hits[i].Installed = false
		hits[i].InstalledVersionID = ""
		if rec, ok := byProject[hits[i].ProjectID]; ok {
			hits[i].Installed = true
			hits[i].InstalledVersionID = rec.VersionID
			continue
		}
		for _, version := range byHash {
			if version.ProjectID == hits[i].ProjectID {
				hits[i].Installed = true
				hits[i].InstalledVersionID = version.ID
				break
			}
		}
	}
}

// ModrinthVersions lists versions of a project filtered by the given
// Minecraft version and loader. Empty values mean "any" (used when
// browsing modpacks from Create without an instance context).
func (s *ContentService) ModrinthVersions(ctx context.Context, projectID, kind, mcVersion, loader string) ([]content.Version, error) {
	if projectID == "" {
		return nil, NewValidationError("Pick a project first.", "project")
	}
	versions, err := s.manager().ModrinthVersions(ctx, projectID, kind, mcVersion, loader)
	if err != nil {
		return nil, contentErr(err, "Unable to load versions from Modrinth.")
	}
	return versions, nil
}

// ModrinthProject fetches one project detail.
func (s *ContentService) ModrinthProject(ctx context.Context, projectID string) (*content.Project, error) {
	if projectID == "" {
		return nil, NewValidationError("Pick a project first.", "project")
	}
	project, err := s.manager().ModrinthProject(ctx, projectID)
	if err != nil {
		return nil, contentErr(err, "Unable to load the project from Modrinth.")
	}
	return project, nil
}

// ModrinthDependencies resolves one version's dependencies using the
// given Minecraft version and loader filters. Empty values mean "any".
func (s *ContentService) ModrinthDependencies(ctx context.Context, instanceID, versionID, kind, mcVersion, loader, world string) ([]content.ResolvedDependency, error) {
	if versionID == "" {
		return nil, NewValidationError("Pick a version first.", "version")
	}
	version, err := s.manager().ModrinthVersion(ctx, versionID)
	if err != nil {
		return nil, contentErr(err, "Unable to load the version from Modrinth.")
	}
	deps, err := s.manager().Modrinth().ResolveDependencies(ctx, version, kind, mcVersion, loader)
	if err != nil {
		return nil, contentErr(err, "Unable to resolve dependencies.")
	}
	if instanceID != "" {
		for i := range deps {
			if deps[i].ProjectID == "" {
				continue
			}
			var rec content.InstalledRecord
			var ok bool
			if kind == string(content.KindDatapack) {
				rec, ok = s.manager().FindInstalledByProjectInWorld(instanceID, deps[i].ProjectID, world)
			} else {
				rec, ok = s.manager().FindInstalledByProject(instanceID, deps[i].ProjectID)
			}
			if ok {
				deps[i].Installed = rec.VersionID == deps[i].VersionID || deps[i].VersionID == ""
			}
		}
	}
	return deps, nil
}

// InstallModrinthContent installs a Modrinth version and its required
// dependencies into the instance.
func (s *ContentService) InstallModrinthContent(ctx context.Context, instanceID string, req content.InstallRequest, progress content.DownloadProgressFunc) (content.InstalledRecord, error) {
	if instanceID == "" || req.VersionID == "" || req.Kind == "" {
		return content.InstalledRecord{}, NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if _, err := s.instance(instanceID); err != nil {
		return content.InstalledRecord{}, err
	}
	record, err := s.manager().InstallWithDependencies(ctx, instanceID, req, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.InstalledRecord{}, NewCancelledError("Download cancelled.")
		}
		return content.InstalledRecord{}, contentErr(err, "Unable to install the content from Modrinth.")
	}
	return record, nil
}

// UpdateInstalledModrinth updates an installed project to the latest
// compatible version, reporting whether anything changed.
func (s *ContentService) UpdateInstalledModrinth(ctx context.Context, instanceID, projectID string, progress content.DownloadProgressFunc) (content.InstalledRecord, bool, error) {
	if instanceID == "" || projectID == "" {
		return content.InstalledRecord{}, false, NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	record, updated, err := s.manager().UpdateInstalledModrinth(ctx, instanceID, projectID, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.InstalledRecord{}, false, NewCancelledError("Download cancelled.")
		}
		return content.InstalledRecord{}, false, contentErr(err, "Unable to update the content from Modrinth.")
	}
	return record, updated, nil
}

// ModrinthIconBytes fetches a project icon (allowlisted hosts only,
// size-capped) for in-app preview.
func (s *ContentService) ModrinthIconBytes(ctx context.Context, rawURL string) ([]byte, error) {
	if rawURL == "" {
		return nil, NewValidationError("No icon for this project.", "icon")
	}
	if err := security.ValidateArtifactURL(rawURL); err != nil {
		return nil, NewValidationError("Icon address is not trusted.", "icon")
	}
	data, err := s.manager().Modrinth().DownloadBytes(ctx, rawURL, 512<<10)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, NewCancelledError("Download cancelled.")
		}
		return nil, contentErr(err, "Unable to load the project icon.")
	}
	return data, nil
}

// RefreshInstanceIcon re-downloads a modpack-supplied Modrinth icon.
// Instances without an icon source (manual icons, no icon) are untouched.
func (s *ContentService) RefreshInstanceIcon(ctx context.Context, instanceID string) error {
	if instanceID == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	if err := s.manager().RefreshModrinthIcon(ctx, instanceID); err != nil {
		if errors.Is(err, context.Canceled) {
			return NewCancelledError("Download cancelled.")
		}
		return contentErr(err, "Unable to refresh the instance icon.")
	}
	return nil
}

func (s *ContentService) instance(id string) (instanceView, error) {
	if id == "" || s.Instances == nil {
		if id == "" {
			return instanceView{}, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
		}
		return instanceView{}, NewInternalError("Unable to load the instance.")
	}
	inst, err := s.Instances.Get(id)
	if err != nil {
		return instanceView{}, NewNotFoundError("Instance not found.")
	}
	return instanceView{MCVersion: inst.MCVersion, Loader: string(inst.Loader)}, nil
}

type instanceView struct {
	MCVersion string
	Loader    string
}

// InstallModpack installs a Modrinth modpack version as a new instance.
// name, when non-empty, overrides the instance name.
func (s *ContentService) InstallModpack(ctx context.Context, versionID, name string, progress content.DownloadProgressFunc) (content.ModpackInstallResult, error) {
	if versionID == "" {
		return content.ModpackInstallResult{}, NewValidationError("Pick a modpack version first.", "version")
	}
	result, err := s.manager().InstallModpack(ctx, versionID, name, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.ModpackInstallResult{}, NewCancelledError("Modpack install cancelled.")
		}
		return content.ModpackInstallResult{}, contentErr(err, "Unable to install the modpack from Modrinth.")
	}
	return result, nil
}
