package services

import (
	"context"
	"errors"
	"path/filepath"

	"plumelauncher/internal/content"
)

// PreviewImport inspects an import source without writing anything.
func (s *ContentService) PreviewImport(ctx context.Context, sourcePath string) (content.ImportPreview, error) {
	if sourcePath == "" {
		return content.ImportPreview{}, NewValidationError("Pick a file or folder to import.", "source")
	}
	preview, err := s.manager().PreviewImport(ctx, sourcePath)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.ImportPreview{}, NewCancelledError("Import cancelled.")
		}
		return content.ImportPreview{}, contentErr(err, "Unable to read that import source.")
	}
	return preview, nil
}

// ImportInstance imports a .mrpack, Plume archive, or Prism/MultiMC folder
// or zip as a new instance.
func (s *ContentService) ImportInstance(ctx context.Context, sourcePath, name string, includeWorlds bool, progress content.DownloadProgressFunc) (content.ImportResult, error) {
	if sourcePath == "" {
		return content.ImportResult{}, NewValidationError("Pick a file or folder to import.", "source")
	}
	result, err := s.manager().ImportInstance(ctx, sourcePath, content.ImportOptions{Name: name, IncludeWorlds: includeWorlds}, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.ImportResult{}, NewCancelledError("Import cancelled.")
		}
		return content.ImportResult{}, contentErr(err, "Unable to import that source.")
	}
	return result, nil
}

// ExportInstance writes an instance to the selected archive format.
func (s *ContentService) ExportInstance(ctx context.Context, instanceID, format, destination string, includeWorlds bool, progress content.DownloadProgressFunc) (content.ExportResult, error) {
	if instanceID == "" {
		return content.ExportResult{}, NewValidationError("Open an instance before exporting.", "id")
	}
	if destination == "" {
		return content.ExportResult{}, NewValidationError("Pick where to save the export.", "destination")
	}
	if format == "" {
		format = content.ExportFormatPlume
	}
	if format != content.ExportFormatPlume && format != content.ExportFormatMRPack && format != content.ExportFormatPrism {
		return content.ExportResult{}, NewValidationError("Pick a valid export format.", "format")
	}
	if !filepath.IsAbs(destination) {
		return content.ExportResult{}, NewValidationError("Pick a valid export destination.", "destination")
	}
	result, err := s.manager().ExportInstance(ctx, instanceID, content.ExportOptions{
		Format:          format,
		DestinationPath: destination,
		IncludeWorlds:   includeWorlds,
	}, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return content.ExportResult{}, NewCancelledError("Export cancelled.")
		}
		return content.ExportResult{}, contentErr(err, "Unable to export this instance.")
	}
	return result, nil
}
