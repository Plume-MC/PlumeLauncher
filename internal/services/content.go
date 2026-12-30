package services

import (
	"context"
	"errors"
	"strings"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
)

// ContentService exposes local content operations for one instance.
type ContentService struct {
	DataRoot  string
	Instances *instances.Manager
	Content   *content.Manager
}

// NewContentService builds a content service over the instance manager.
func NewContentService(dataRoot string, inst *instances.Manager) *ContentService {
	return &ContentService{
		DataRoot:  dataRoot,
		Instances: inst,
		Content:   content.NewManager(dataRoot, inst),
	}
}

func (s *ContentService) manager() *content.Manager {
	if s.Content != nil {
		return s.Content
	}
	return content.NewManager(s.DataRoot, s.Instances)
}

func contentErr(err error, fallback string) error {
	switch {
	case errors.Is(err, content.ErrNotFound):
		return NewNotFoundError("Content not found.")
	case errors.Is(err, content.ErrConflict):
		return NewConflictError("That file already exists.")
	case errors.Is(err, content.ErrUnsupportedLoader):
		return NewIncompatibleError("This modpack or instance uses a loader that is not supported yet. Forge and NeoForge support is coming in a later update.")
	case errors.Is(err, content.ErrValidation):
		return NewValidationError("That content request is not valid.", "content")
	case errors.Is(err, content.ErrUpstream):
		return NewUpstreamError(fallback)
	case errors.Is(err, content.ErrIntegrity):
		return NewIntegrityError("Downloaded file failed its integrity check.")
	default:
		return NewInternalError(fallback)
	}
}

func parseSimpleKind(kind string) (content.Kind, error) {
	switch content.Kind(strings.ToLower(kind)) {
	case content.KindMod:
		return content.KindMod, nil
	case content.KindResourcePack:
		return content.KindResourcePack, nil
	case content.KindShaderPack:
		return content.KindShaderPack, nil
	}
	return "", NewValidationError("Pick a valid content type.", "kind")
}

// ListContent lists mods, resource packs, or shader packs for an instance.
func (s *ContentService) ListContent(instanceID, kind string) ([]content.Entry, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	k, err := parseSimpleKind(kind)
	if err != nil {
		return nil, err
	}
	entries, err := s.manager().ListContent(instanceID, k)
	if err != nil {
		return nil, contentErr(err, "Unable to list content.")
	}
	return entries, nil
}

// SetContentEnabled enables or disables one mod/resource pack/shader pack.
func (s *ContentService) SetContentEnabled(instanceID, kind, name string, enabled bool) error {
	if instanceID == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	k, err := parseSimpleKind(kind)
	if err != nil {
		return err
	}
	if err := s.manager().SetContentEnabled(instanceID, k, name, enabled); err != nil {
		return contentErr(err, "Unable to update the content file.")
	}
	return nil
}

// RemoveContent removes one mod/resource pack/shader pack file.
func (s *ContentService) RemoveContent(instanceID, kind, name string) error {
	if instanceID == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	k, err := parseSimpleKind(kind)
	if err != nil {
		return err
	}
	if err := s.manager().RemoveContent(instanceID, k, name); err != nil {
		return contentErr(err, "Unable to remove the content file.")
	}
	return nil
}

// ListDatapacks lists datapacks across the instance's worlds.
func (s *ContentService) ListDatapacks(instanceID string) ([]content.Entry, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	entries, err := s.manager().ListDatapacks(instanceID)
	if err != nil {
		return nil, contentErr(err, "Unable to list datapacks.")
	}
	return entries, nil
}

// SetDatapackEnabled enables or disables one datapack in one world.
func (s *ContentService) SetDatapackEnabled(instanceID, world, name string, enabled bool) error {
	if instanceID == "" || world == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if err := s.manager().SetDatapackEnabled(instanceID, world, name, enabled); err != nil {
		return contentErr(err, "Unable to update the datapack.")
	}
	return nil
}

// RemoveDatapack removes one datapack from one world.
func (s *ContentService) RemoveDatapack(instanceID, world, name string) error {
	if instanceID == "" || world == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if err := s.manager().RemoveDatapack(instanceID, world, name); err != nil {
		return contentErr(err, "Unable to remove the datapack.")
	}
	return nil
}

// ListWorlds lists the instance's saved worlds.
func (s *ContentService) ListWorlds(instanceID string) ([]content.World, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	worlds, err := s.manager().ListWorlds(instanceID)
	if err != nil {
		return nil, contentErr(err, "Unable to list worlds.")
	}
	return worlds, nil
}

// BackupWorld backs up one world and returns the archive name.
func (s *ContentService) BackupWorld(ctx context.Context, instanceID, name string) (string, error) {
	if instanceID == "" || name == "" {
		return "", NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	archive, err := s.manager().BackupWorld(ctx, instanceID, name)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", NewCancelledError("World backup cancelled.")
		}
		return "", contentErr(err, "Unable to back up the world.")
	}
	return archive, nil
}

// ListWorldBackups lists backup archives for the instance.
func (s *ContentService) ListWorldBackups(instanceID string) ([]string, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	backups, err := s.manager().ListWorldBackups(instanceID)
	if err != nil {
		return nil, contentErr(err, "Unable to list world backups.")
	}
	return backups, nil
}

// RestoreWorld restores one backup archive as a new world folder.
func (s *ContentService) RestoreWorld(ctx context.Context, instanceID, archive string) (string, error) {
	if instanceID == "" || archive == "" {
		return "", NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	target, err := s.manager().RestoreWorld(ctx, instanceID, archive)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", NewCancelledError("World restore cancelled.")
		}
		return "", contentErr(err, "Unable to restore the world.")
	}
	return target, nil
}

// ImportWorld imports a world from a zip file or folder path.
func (s *ContentService) ImportWorld(ctx context.Context, instanceID, sourcePath, targetName string) (string, error) {
	if instanceID == "" || sourcePath == "" || targetName == "" {
		return "", NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	target, err := s.manager().ImportWorld(ctx, instanceID, sourcePath, targetName)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", NewCancelledError("World import cancelled.")
		}
		return "", contentErr(err, "Unable to import the world. Check that it is a valid world folder or zip.")
	}
	return target, nil
}

// DeleteWorld backs up a world and then removes it.
func (s *ContentService) DeleteWorld(ctx context.Context, instanceID, name string) (string, error) {
	if instanceID == "" || name == "" {
		return "", NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	archive, err := s.manager().DeleteWorld(ctx, instanceID, name)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", NewCancelledError("World delete cancelled.")
		}
		return "", contentErr(err, "Unable to delete the world.")
	}
	return archive, nil
}

// ListServers lists the instance's multiplayer server list.
func (s *ContentService) ListServers(instanceID string) ([]content.ServerEntry, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	entries, err := s.manager().ListServers(instanceID)
	if err != nil {
		return nil, contentErr(err, "Unable to list servers.")
	}
	return entries, nil
}

// AddServer appends one entry to the server list.
func (s *ContentService) AddServer(instanceID, name, address string) error {
	if instanceID == "" || name == "" || address == "" {
		return NewValidationError("Enter a server name and address.", "server")
	}
	if err := s.manager().AddServer(instanceID, name, address); err != nil {
		return contentErr(err, "Unable to add the server.")
	}
	return nil
}

// UpdateServer changes one server list entry.
func (s *ContentService) UpdateServer(instanceID string, index int, name, address string) error {
	if instanceID == "" || name == "" || address == "" {
		return NewValidationError("Enter a server name and address.", "server")
	}
	if err := s.manager().UpdateServer(instanceID, index, name, address); err != nil {
		return contentErr(err, "Unable to save the server.")
	}
	return nil
}

// RemoveServer deletes one server list entry.
func (s *ContentService) RemoveServer(instanceID string, index int) error {
	if instanceID == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	if err := s.manager().RemoveServer(instanceID, index); err != nil {
		return contentErr(err, "Unable to remove the server.")
	}
	return nil
}

// ListScreenshots lists the instance's screenshots.
func (s *ContentService) ListScreenshots(instanceID string) ([]content.Screenshot, error) {
	if instanceID == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "id")
	}
	shots, err := s.manager().ListScreenshots(instanceID)
	if err != nil {
		return nil, contentErr(err, "Unable to list screenshots.")
	}
	return shots, nil
}

// OpenScreenshot opens one screenshot in the OS image viewer.
func (s *ContentService) OpenScreenshot(instanceID, name string) error {
	if instanceID == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if err := s.manager().OpenScreenshot(instanceID, name); err != nil {
		return contentErr(err, "Unable to open the screenshot.")
	}
	return nil
}

// RemoveScreenshot deletes one screenshot file.
func (s *ContentService) RemoveScreenshot(instanceID, name string) error {
	if instanceID == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if err := s.manager().RemoveScreenshot(instanceID, name); err != nil {
		return contentErr(err, "Unable to remove the screenshot.")
	}
	return nil
}

// RevealScreenshot opens the folder containing one screenshot.
func (s *ContentService) RevealScreenshot(instanceID, name string) error {
	if instanceID == "" || name == "" {
		return NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	if err := s.manager().RevealScreenshot(instanceID, name); err != nil {
		return contentErr(err, "Unable to open the screenshot folder.")
	}
	return nil
}

// ScreenshotPNGBytes reads one screenshot as PNG data for clipboard copy.
func (s *ContentService) ScreenshotPNGBytes(instanceID, name string) ([]byte, error) {
	if instanceID == "" || name == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	data, err := s.manager().ScreenshotPNGBytes(instanceID, name)
	if err != nil {
		return nil, contentErr(err, "Unable to read the screenshot.")
	}
	return data, nil
}

// ScreenshotBytes reads one screenshot for in-app preview.
func (s *ContentService) ScreenshotBytes(instanceID, name string) ([]byte, error) {
	if instanceID == "" || name == "" {
		return nil, NewValidationError("Something went wrong. Restart the launcher and try again.", "content")
	}
	data, err := s.manager().ScreenshotBytes(instanceID, name)
	if err != nil {
		return nil, contentErr(err, "Unable to read the screenshot.")
	}
	return data, nil
}
