package content

import "context"

const (
	ExportFormatPlume  = "plume"
	ExportFormatMRPack = "mrpack"
	ExportFormatPrism  = "prism"
)

// ExportOptions selects the output container and what optional payload is
// included. Worlds are opt-in for every format; logs and screenshots are
// never exported.
type ExportOptions struct {
	Format          string
	DestinationPath string
	IncludeWorlds   bool
}

type ExportResult struct {
	Path       string
	FileCount  int
	TotalBytes int64
}

type ImportResult struct {
	InstanceID   string
	InstanceName string
}

// ExportInstance writes one instance to the requested archive format.
func (m *Manager) ExportInstance(ctx context.Context, instanceID string, opts ExportOptions, progress DownloadProgressFunc) (ExportResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	switch opts.Format {
	case ExportFormatPlume:
		return m.exportPlumeArchive(ctx, instanceID, opts, progress)
	case ExportFormatMRPack:
		return m.exportMRPack(ctx, instanceID, opts, progress)
	case ExportFormatPrism:
		return m.exportPrism(ctx, instanceID, opts, progress)
	default:
		return ExportResult{}, ErrValidation
	}
}
