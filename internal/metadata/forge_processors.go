package metadata

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxProcessorOutput = 64 << 10

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len() < b.max {
		remain := b.max - b.buf.Len()
		if len(p) > remain {
			b.buf.Write(p[:remain])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

// RunClientProcessors executes verified Forge/NeoForge install_profile.json
// client processors. The installer must already be hash-verified and cached;
// arguments are validated before execution, no shell is involved, and
// declared outputs are verified after each step.
func (c *Client) RunClientProcessors(ctx context.Context, loader, gameVersion, loaderVersion, javaPath string) error {
	if loader != "forge" && loader != "neoforge" {
		return nil
	}
	if loader == "neoforge" {
		loaderVersion = normalizeNeoForgeLoaderVersion(gameVersion, loaderVersion)
	}
	installerPath := c.InstallerCachePath(loader, gameVersion, loaderVersion)
	if err := verifyCachedInstaller(installerPath); err != nil {
		return fmt.Errorf("verify %s installer: %w", loader, err)
	}
	_, profile, err := parseInstallerJAR(installerPath, "")
	if err != nil {
		return fmt.Errorf("load %s install profile: %w", loader, err)
	}
	if profile == nil || len(profile.Processors) == 0 {
		return nil
	}
	if profile.Spec != 1 {
		return fmt.Errorf("%s installer profile spec %d is not supported", loader, profile.Spec)
	}
	if javaPath == "" {
		return fmt.Errorf("java executable required to run %s processors", loader)
	}

	libRoot := filepath.Join(c.dataRoot, ResolveLibraryDir())
	mcJar := filepath.Join(c.dataRoot, "versions", gameVersion, gameVersion+".jar")
	if err := os.MkdirAll(filepath.Join(c.dataRoot, "cache"), 0o755); err != nil {
		return err
	}
	extractDir, err := os.MkdirTemp(filepath.Join(c.dataRoot, "cache"), "loader-proc-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(extractDir)

	if err := extractInstallerResources(installerPath, libRoot, extractDir); err != nil {
		return fmt.Errorf("extract installer resources: %w", err)
	}

	vars := map[string]string{
		"SIDE":          "client",
		"MINECRAFT_JAR": mcJar,
		"ROOT":          c.dataRoot,
		"INSTALLER":     installerPath,
		"LIBRARY_DIR":   libRoot,
	}
	for k, v := range profile.Data {
		raw := v.Client
		if raw == "" {
			continue
		}
		resolved, err := resolveDataValue(raw, libRoot, extractDir)
		if err != nil {
			return fmt.Errorf("profile data %s: %w", k, err)
		}
		vars[k] = resolved
	}

	sep := ":"
	if runtime.GOOS == "windows" {
		sep = ";"
	}
	allowedRoots := []string{c.dataRoot, extractDir}

	for idx, proc := range profile.Processors {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !processorMatchesSide(proc.Sides, "client") {
			continue
		}
		outputs := processorOutputSpec(proc, vars, libRoot, extractDir)
		if len(outputs) > 0 && processorOutputsValid(outputs, vars, libRoot, extractDir) {
			continue
		}
		jarPath := filepath.Join(libRoot, ResolveMavenPath(proc.Jar))
		if err := ensureUnderRoots(jarPath, allowedRoots); err != nil {
			return fmt.Errorf("processor %d jar path: %w", idx, err)
		}
		mainClass, err := readJarMainClass(jarPath)
		if err != nil {
			return fmt.Errorf("processor %d (%s) main class: %w", idx, proc.Jar, err)
		}
		cp := []string{jarPath}
		for _, coord := range proc.Classpath {
			rel := ResolveMavenPath(coord)
			if rel == "" {
				return fmt.Errorf("processor %d invalid classpath %q", idx, coord)
			}
			p := filepath.Join(libRoot, rel)
			if err := ensureUnderRoots(p, allowedRoots); err != nil {
				return fmt.Errorf("processor %d classpath: %w", idx, err)
			}
			cp = append(cp, p)
		}
		args := make([]string, 0, len(proc.Args)+3)
		args = append(args, "-cp", strings.Join(cp, sep), mainClass)
		for _, rawArg := range proc.Args {
			arg := expandProcessorArg(rawArg, vars, libRoot, extractDir)
			if err := validateProcessorArg(arg, allowedRoots); err != nil {
				return fmt.Errorf("processor %d argument rejected: %w", idx, err)
			}
			args = append(args, arg)
		}
		runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		cmd := exec.CommandContext(runCtx, javaPath, args...)
		cmd.Dir = c.dataRoot
		var stderr limitedBuffer
		stderr.max = maxProcessorOutput
		cmd.Stderr = &stderr
		runErr := cmd.Run()
		cancel()
		if runErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("processor %d (%s) failed: %w: %s", idx, proc.Jar, runErr, strings.TrimSpace(stderr.buf.String()))
		}
		if len(outputs) > 0 && !processorOutputsValid(outputs, vars, libRoot, extractDir) {
			return fmt.Errorf("processor %d (%s) did not produce valid outputs", idx, proc.Jar)
		}
	}
	return nil
}

func verifyCachedInstaller(installerPath string) error {
	data, err := os.ReadFile(installerPath + ".sha1")
	if err != nil {
		return fmt.Errorf("missing cached installer checksum")
	}
	want := strings.ToLower(strings.TrimSpace(string(data)))
	if len(want) != 40 {
		return fmt.Errorf("invalid cached installer checksum")
	}
	f, err := os.Open(installerPath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return fmt.Errorf("installer checksum mismatch")
	}
	return nil
}

func ensureUnderRoots(target string, roots []string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	for _, root := range roots {
		rootAbs, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(rootAbs, abs)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil
		}
	}
	return fmt.Errorf("path escapes allowed roots: %s", target)
}

func validateProcessorArg(arg string, roots []string) error {
	if arg == "" {
		return nil
	}
	if strings.ContainsRune(arg, 0) || strings.ContainsAny(arg, "\r\n") {
		return fmt.Errorf("control character in argument")
	}
	if strings.HasPrefix(arg, "@") {
		return fmt.Errorf("java argument files are not allowed")
	}
	if strings.Contains(arg, "..") && (strings.HasPrefix(arg, "..") || strings.Contains(arg, string(filepath.Separator)+"..")) {
		return fmt.Errorf("path traversal in argument")
	}
	if filepath.IsAbs(arg) || (len(arg) >= 2 && arg[1] == ':') || strings.HasPrefix(arg, "\\") {
		return ensureUnderRoots(arg, roots)
	}
	return nil
}

func processorMatchesSide(sides []string, target string) bool {
	if len(sides) == 0 {
		return true
	}
	for _, s := range sides {
		if s == target {
			return true
		}
	}
	return false
}

func resolveProcessorToken(raw, libRoot, extractDir string) string {
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		coord := raw[1 : len(raw)-1]
		if rel := ResolveMavenPath(coord); rel != "" {
			return filepath.Join(libRoot, rel)
		}
	}
	if strings.HasPrefix(raw, "'") && strings.HasSuffix(raw, "'") && len(raw) >= 2 {
		return raw[1 : len(raw)-1]
	}
	if strings.HasPrefix(raw, "/") {
		return filepath.Join(extractDir, filepath.FromSlash(strings.TrimPrefix(raw, "/")))
	}
	return raw
}

// resolveDataValue resolves profile data tokens strictly: bracket Maven
// coordinates, quoted literals, and /data paths. Unknown forms are rejected.
func resolveDataValue(raw, libRoot, extractDir string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty profile data value")
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		coord := raw[1 : len(raw)-1]
		rel := ResolveMavenPath(coord)
		if rel == "" || ValidatePath(rel) != nil {
			return "", fmt.Errorf("invalid maven coordinate %q", coord)
		}
		return filepath.Join(libRoot, filepath.FromSlash(rel)), nil
	}
	if strings.HasPrefix(raw, "'") && strings.HasSuffix(raw, "'") && len(raw) >= 2 {
		return raw[1 : len(raw)-1], nil
	}
	if strings.HasPrefix(raw, "/") {
		rel := strings.TrimPrefix(raw, "/")
		if ValidatePath(rel) != nil {
			return "", fmt.Errorf("invalid data path %q", raw)
		}
		return filepath.Join(extractDir, filepath.FromSlash(rel)), nil
	}
	return raw, nil
}

func expandProcessorArg(arg string, vars map[string]string, libRoot, extractDir string) string {
	if strings.HasPrefix(arg, "[") && strings.HasSuffix(arg, "]") {
		return resolveProcessorToken(arg, libRoot, extractDir)
	}
	if strings.HasPrefix(arg, "{") && strings.HasSuffix(arg, "}") {
		key := arg[1 : len(arg)-1]
		if val, ok := vars[key]; ok {
			return val
		}
	}
	out := arg
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{"+k+"}", v)
	}
	return out
}

// processorOutputSpec returns declared processor outputs or, for older
// installer profiles that omit outputs, the files named by output flags.
func processorOutputSpec(proc ForgeProcessor, vars map[string]string, libRoot, extractDir string) map[string]string {
	if len(proc.Outputs) > 0 {
		return proc.Outputs
	}
	out := map[string]string{}
	for i := 0; i+1 < len(proc.Args); i++ {
		switch proc.Args[i] {
		case "--output", "--slim", "--extra", "--to":
			raw := proc.Args[i+1]
			if !strings.Contains(raw, "{") {
				continue
			}
			target := expandProcessorArg(raw, vars, libRoot, extractDir)
			if !filepath.IsAbs(target) {
				continue
			}
			hash := ""
			for k, v := range vars {
				if !strings.HasSuffix(k, "_SHA") {
					continue
				}
				if vars[strings.TrimSuffix(k, "_SHA")] == target {
					hash = v
					break
				}
			}
			out[target] = hash
		}
	}
	return out
}

func processorOutputsValid(outputs map[string]string, vars map[string]string, libRoot, extractDir string) bool {
	for rawPath, rawHash := range outputs {
		targetPath := expandProcessorArg(rawPath, vars, libRoot, extractDir)
		expectedHash := strings.Trim(expandProcessorArg(rawHash, vars, libRoot, extractDir), "'\"")
		if expectedHash == "" {
			if _, err := os.Stat(targetPath); err != nil {
				return false
			}
			continue
		}
		f, err := os.Open(targetPath)
		if err != nil {
			return false
		}
		h := sha1.New()
		_, copyErr := io.Copy(h, f)
		f.Close()
		if copyErr != nil {
			return false
		}
		if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expectedHash) {
			return false
		}
	}
	return true
}

func extractInstallerResources(installerPath, libRoot, extractDir string) error {
	zr, err := zip.OpenReader(installerPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean := strings.TrimPrefix(filepath.ToSlash(f.Name), "/")
		var dest string
		switch {
		case strings.HasPrefix(clean, "maven/"):
			rel := strings.TrimPrefix(clean, "maven/")
			if err := ValidatePath(rel); err != nil {
				return fmt.Errorf("unsafe installer entry %q", f.Name)
			}
			dest = filepath.Join(libRoot, filepath.FromSlash(rel))
			if _, err := os.Stat(dest); err == nil {
				continue
			}
		case strings.HasPrefix(clean, "data/"):
			if err := ValidatePath(clean); err != nil {
				return fmt.Errorf("unsafe installer entry %q", f.Name)
			}
			dest = filepath.Join(extractDir, filepath.FromSlash(clean))
		default:
			continue
		}
		data, err := readZipFile(f)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func readJarMainClass(jarPath string) (string, error) {
	zr, err := zip.OpenReader(jarPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if strings.EqualFold(f.Name, "META-INF/MANIFEST.MF") {
			data, err := readZipFile(f)
			if err != nil {
				return "", err
			}
			for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
				if strings.HasPrefix(line, "Main-Class:") {
					return strings.TrimSpace(strings.TrimPrefix(line, "Main-Class:")), nil
				}
			}
		}
	}
	return "", fmt.Errorf("Main-Class not found in %s", jarPath)
}
