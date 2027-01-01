package content

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"plumelauncher/internal/instances"
)

type prismPack struct {
	Components []struct {
		UID     string `json:"uid"`
		Version string `json:"version"`
	} `json:"components"`
}

type prismInstance struct {
	Loader        instances.LoaderType
	LoaderVersion string
	MCVersion     string
	Name          string
	MinRamMB      *int
	MaxRamMB      *int
	ResolutionW   *int
	ResolutionH   *int
	JVMArgs       *string
	WindowMode    *string
	GPUPreference *string
}

func parseInstanceCfg(r io.Reader) (map[string]string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxManifestBytes))
	if err != nil {
		return nil, ErrValidation
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "[") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func parseMMCPack(r io.Reader) (*prismPack, error) {
	limited := io.LimitReader(r, maxManifestBytes+1)
	var p prismPack
	if err := json.NewDecoder(limited).Decode(&p); err != nil {
		return nil, ErrValidation
	}
	if len(p.Components) == 0 {
		return nil, ErrValidation
	}
	return &p, nil
}

// resolvePrismInstance maps a Prism/MultiMC mmc-pack.json to the launcher's
// Minecraft version and supported loader.
func resolvePrismInstance(cfg map[string]string, pack *prismPack) (prismInstance, error) {
	out := prismInstance{Name: cfg["name"]}
	for _, c := range pack.Components {
		switch c.UID {
		case "net.minecraft":
			out.MCVersion = c.Version
		case "net.fabricmc.fabric-loader":
			out.Loader, out.LoaderVersion = instances.LoaderFabric, c.Version
		case "org.quiltmc.quilt-loader":
			out.Loader, out.LoaderVersion = instances.LoaderQuilt, c.Version
		case "net.minecraftforge":
			out.Loader, out.LoaderVersion = instances.LoaderForge, c.Version
		case "net.neoforged", "net.neoforged.neoforge":
			out.Loader, out.LoaderVersion = instances.LoaderNeoForge, c.Version
		case "org.legacyfabric.legacy-fabric-loader", "net.legacyfabric.legacy-fabric-loader", "legacyfabric":
			out.Loader, out.LoaderVersion = instances.LoaderLegacyFabric, c.Version
		case "com.mumfrey.liteloader":
			return prismInstance{}, unsupportedLoaderError(c.UID)
		}
	}
	if strings.TrimSpace(out.MCVersion) == "" {
		return prismInstance{}, ErrValidation
	}
	if out.Loader == "" {
		out.Loader = instances.LoaderVanilla
	}
	if out.Loader != instances.LoaderVanilla && strings.TrimSpace(out.LoaderVersion) == "" {
		return prismInstance{}, ErrValidation
	}
	if out.Name == "" || strings.ContainsAny(out.Name, "/\\") || strings.ContainsRune(out.Name, 0) {
		out.Name = "Imported Instance"
	}
	for key, target := range map[string]**int{
		"MinMemAlloc": &out.MinRamMB, "MaxMemAlloc": &out.MaxRamMB,
		"PlumeResolutionW": &out.ResolutionW, "PlumeResolutionH": &out.ResolutionH,
	} {
		if raw := cfg[key]; raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				v := n
				*target = &v
			}
		}
	}
	for key, target := range map[string]**string{
		"PlumeJvmArgs": &out.JVMArgs, "PlumeWindowMode": &out.WindowMode, "PlumeGpuPreference": &out.GPUPreference,
	} {
		if raw := cfg[key]; raw != "" {
			v := strings.TrimSpace(raw)
			if v != "" && !strings.ContainsAny(v, "\r\n") {
				*target = &v
			}
		}
	}
	return out, nil
}

// findPrismRoot locates the folder holding instance.cfg inside an extracted
// Prism/MultiMC archive or unpacked instance directory.
func findPrismRoot(dir string) (string, error) {
	if info, err := os.Stat(filepath.Join(dir, "instance.cfg")); err == nil && !info.IsDir() {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var found string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		candidate := filepath.Join(dir, e.Name())
		if info, err := os.Stat(filepath.Join(candidate, "instance.cfg")); err == nil && !info.IsDir() {
			if found != "" {
				return "", ErrValidation
			}
			found = candidate
		}
	}
	if found == "" {
		return "", ErrValidation
	}
	return found, nil
}

func prismMinecraftDir(root string) (string, error) {
	for _, name := range []string{".minecraft", "minecraft"} {
		candidate := filepath.Join(root, name)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", ErrValidation
}

var prismContentDirs = []string{"mods", "resourcepacks", "shaderpacks", "config", "saves"}
var prismRootFiles = map[string]struct{}{
	"options.txt": {}, "optionsof.txt": {}, "optionsshaders.txt": {}, "iris.properties": {},
}

func copyPrismContent(ctx context.Context, srcGame, dstGame string, includeWorlds bool) error {
	for _, dir := range prismContentDirs {
		if dir == "saves" && !includeWorlds {
			continue
		}
		root := filepath.Join(srcGame, dir)
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(srcGame, path)
			if err != nil {
				return err
			}
			slash := filepath.ToSlash(rel)
			if err := validateArchivePath(slash); err != nil {
				return err
			}
			dst := filepath.Join(dstGame, filepath.FromSlash(slash))
			if d.IsDir() {
				return os.MkdirAll(dst, 0o755)
			}
			if !d.Type().IsRegular() {
				return nil
			}
			return copyFileContext(ctx, path, dst)
		})
		if err != nil {
			return err
		}
	}
	for name := range prismRootFiles {
		src := filepath.Join(srcGame, name)
		if info, err := os.Lstat(src); err != nil || !info.Mode().IsRegular() {
			continue
		}
		if err := copyFileContext(ctx, src, filepath.Join(dstGame, name)); err != nil {
			return err
		}
	}
	return nil
}

func copyFileContext(ctx context.Context, src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := copyWithContext(ctx, out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// ImportPrism imports a Prism/MultiMC instance from a folder or zip as a
// new Plume instance. Unsupported loaders are rejected before any write.
func (m *Manager) ImportPrism(ctx context.Context, sourcePath, nameOverride string, includeWorlds bool, progress DownloadProgressFunc) (ImportResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return ImportResult{}, ErrValidation
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return ImportResult{}, ErrNotFound
		}
		return ImportResult{}, err
	}
	staging, err := m.stagingDir("prism")
	if err != nil {
		return ImportResult{}, err
	}
	defer os.RemoveAll(staging)

	var prismRoot string
	if info.IsDir() {
		prismRoot, err = findPrismRoot(sourcePath)
		if err != nil {
			return ImportResult{}, err
		}
	} else {
		zr, openErr := openSafeZip(sourcePath)
		if openErr != nil {
			return ImportResult{}, openErr
		}
		extractRoot := filepath.Join(staging, "extracted")
		_, err = extractZipFiles(ctx, zr, extractRoot, func(name string) string { return name })
		zr.Close()
		if err != nil {
			return ImportResult{}, err
		}
		prismRoot, err = findPrismRoot(extractRoot)
		if err != nil {
			return ImportResult{}, err
		}
	}

	cfgFile, err := os.Open(filepath.Join(prismRoot, "instance.cfg"))
	if err != nil {
		return ImportResult{}, ErrValidation
	}
	cfg, err := parseInstanceCfg(cfgFile)
	cfgFile.Close()
	if err != nil {
		return ImportResult{}, err
	}
	packFile, err := os.Open(filepath.Join(prismRoot, "mmc-pack.json"))
	if err != nil {
		return ImportResult{}, ErrValidation
	}
	pack, err := parseMMCPack(packFile)
	packFile.Close()
	if err != nil {
		return ImportResult{}, err
	}
	resolved, err := resolvePrismInstance(cfg, pack)
	if err != nil {
		return ImportResult{}, err
	}
	srcGame, err := prismMinecraftDir(prismRoot)
	if err != nil {
		return ImportResult{}, err
	}

	name := strings.TrimSpace(nameOverride)
	if name == "" {
		name = resolved.Name
	}
	inst, err := m.Instances.CreateWithLoaderVersion(name, resolved.MCVersion, resolved.Loader, resolved.LoaderVersion)
	if err != nil {
		return ImportResult{}, ErrValidation
	}
	success := false
	defer func() {
		if !success {
			_ = m.Instances.Delete(inst.ID)
		}
	}()
	if resolved.MinRamMB != nil || resolved.MaxRamMB != nil || resolved.ResolutionW != nil ||
		resolved.ResolutionH != nil || resolved.JVMArgs != nil || resolved.WindowMode != nil || resolved.GPUPreference != nil {
		if err := m.Instances.UpdateSettings(inst.ID, instances.Settings{
			MinRamMB: resolved.MinRamMB, MaxRamMB: resolved.MaxRamMB,
			ResolutionW: resolved.ResolutionW, ResolutionH: resolved.ResolutionH,
			JVMArgs: resolved.JVMArgs, WindowMode: resolved.WindowMode, GPUPreference: resolved.GPUPreference,
		}); err != nil {
			return ImportResult{}, err
		}
	}
	gameDir, err := m.GameDir(inst.ID)
	if err != nil {
		return ImportResult{}, err
	}
	if err := copyPrismContent(ctx, srcGame, gameDir, includeWorlds); err != nil {
		return ImportResult{}, err
	}
	if progress != nil {
		progress(1, 1)
	}
	success = true
	return ImportResult{InstanceID: inst.ID, InstanceName: inst.Name}, nil
}
