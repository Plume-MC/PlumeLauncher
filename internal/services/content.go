package services

import (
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
	case errors.Is(err, content.ErrValidation):
		return NewValidationError("That content request is not valid.", "content")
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
