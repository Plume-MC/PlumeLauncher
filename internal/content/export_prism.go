package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"plumelauncher/internal/instances"
)

type prismComponent struct {
	UID     string `json:"uid"`
	Version string `json:"version"`
}

func prismLoaderUID(loader instances.LoaderType) (string, bool) {
	switch loader {
	case instances.LoaderFabric:
		return "net.fabricmc.fabric-loader", true
	case instances.LoaderQuilt:
		return "org.quiltmc.quilt-loader", true
	case instances.LoaderForge:
		return "net.minecraftforge", true
	case instances.LoaderNeoForge:
		return "net.neoforged", true
	case instances.LoaderLegacyFabric:
		return "org.legacyfabric.legacy-fabric-loader", true
	case "", instances.LoaderVanilla:
		return "", true
	}
	return "", false
}

func (m *Manager) exportPrism(ctx context.Context, instanceID string, opts ExportOptions, progress DownloadProgressFunc) (ExportResult, error) {
	if strings.TrimSpace(opts.DestinationPath) == "" {
		return ExportResult{}, ErrValidation
	}
	inst, err := m.Instances.Get(instanceID)
	if err != nil {
		return ExportResult{}, ErrNotFound
	}
	loaderUID, ok := prismLoaderUID(inst.Loader)
	if !ok {
		return ExportResult{}, ErrValidation
	}
	if loaderUID != "" && strings.TrimSpace(inst.LoaderVersion) == "" {
		return ExportResult{}, ErrValidation
	}
	files, gameDir, err := m.collectPlumeFiles(instanceID, opts.IncludeWorlds)
	if err != nil {
		return ExportResult{}, err
	}
	var totalBytes int64
	for _, f := range files {
		totalBytes += f.Size
	}

	components := []prismComponent{{UID: "net.minecraft", Version: inst.MCVersion}}
	if loaderUID != "" {
		components = append(components, prismComponent{UID: loaderUID, Version: inst.LoaderVersion})
	}
	var cfg strings.Builder
	cfg.WriteString("InstanceType=OneSix\n")
	safeName := strings.NewReplacer("\r", " ", "\n", " ").Replace(inst.Name)
	cfg.WriteString("name=" + safeName + "\n")
	if inst.Settings.MinRamMB != nil && *inst.Settings.MinRamMB > 0 {
		fmt.Fprintf(&cfg, "MinMemAlloc=%d\n", *inst.Settings.MinRamMB)
	}
	if inst.Settings.MaxRamMB != nil && *inst.Settings.MaxRamMB > 0 {
		fmt.Fprintf(&cfg, "MaxMemAlloc=%d\n", *inst.Settings.MaxRamMB)
	}
	if inst.Settings.ResolutionW != nil && *inst.Settings.ResolutionW > 0 && inst.Settings.ResolutionH != nil && *inst.Settings.ResolutionH > 0 {
		fmt.Fprintf(&cfg, "PlumeResolutionW=%d\nPlumeResolutionH=%d\n", *inst.Settings.ResolutionW, *inst.Settings.ResolutionH)
	}
	for key, v := range map[string]*string{
		"PlumeJvmArgs": inst.Settings.JVMArgs, "PlumeWindowMode": inst.Settings.WindowMode, "PlumeGpuPreference": inst.Settings.GPUPreference,
	} {
		if v != nil {
			clean := strings.TrimSpace(*v)
			if clean != "" && !strings.ContainsAny(clean, "\r\n") {
				fmt.Fprintf(&cfg, "%s=%s\n", key, clean)
			}
		}
	}

	var done int64
	err = writeZipAtomic(ctx, opts.DestinationPath, func(ctx context.Context, zw *zip.Writer) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "instance.cfg", Method: zip.Deflate})
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(cfg.String())); err != nil {
			return err
		}
		w, err = zw.CreateHeader(&zip.FileHeader{Name: "mmc-pack.json", Method: zip.Deflate})
		if err != nil {
			return err
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"formatVersion": 1, "components": components}); err != nil {
			return err
		}
		for _, f := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			src, err := resolveUnderGameDir(gameDir, f.Path)
			if err != nil {
				return err
			}
			in, err := os.Open(src)
			if err != nil {
				return err
			}
			w, err := zw.CreateHeader(&zip.FileHeader{Name: ".minecraft/" + f.Path, Method: zip.Deflate})
			if err != nil {
				in.Close()
				return err
			}
			n, copyErr := copyWithContext(ctx, w, in)
			in.Close()
			if copyErr != nil {
				return copyErr
			}
			done += n
			if progress != nil {
				progress(done, totalBytes)
			}
		}
		return nil
	})
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: opts.DestinationPath, FileCount: len(files), TotalBytes: totalBytes}, nil
}
