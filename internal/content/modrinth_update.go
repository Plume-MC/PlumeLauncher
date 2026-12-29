package content

import (
	"context"
)

// UpdateInstalledModrinth installs the latest compatible version of an
// already-installed Modrinth project. It reports updated=false when the
// installed version already is the latest compatible one.
func (m *Manager) UpdateInstalledModrinth(ctx context.Context, instanceID, projectID string, progress DownloadProgressFunc) (InstalledRecord, bool, error) {
	record, ok := m.FindInstalledByProject(instanceID, projectID)
	if !ok {
		return InstalledRecord{}, false, ErrNotFound
	}
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return InstalledRecord{}, false, ErrNotFound
	}
	versions, err := m.modrinth().Versions(ctx, projectID, record.Kind, inst.MCVersion, string(inst.Loader))
	if err != nil {
		return InstalledRecord{}, false, err
	}
	if len(versions) == 0 {
		return record, false, ErrValidation
	}
	latest := versions[0]
	if latest.ID == record.VersionID {
		return record, false, nil
	}

	updated, err := m.InstallWithDependencies(ctx, instanceID, InstallRequest{
		Kind:      record.Kind,
		VersionID: latest.ID,
		World:     record.World,
	}, progress)
	if err != nil {
		return InstalledRecord{}, false, err
	}
	return updated, true, nil
}
