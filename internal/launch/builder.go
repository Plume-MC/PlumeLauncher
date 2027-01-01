package launch

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"plumelauncher/internal/metadata"
)

// Options holds launch configuration for a Minecraft instance.
type Options struct {
	PlayerName      string
	UUID            string
	AccessToken     string
	UserType        string // "offline", "ely.by", "microsoft"
	VersionID       string
	GameDir         string
	ClasspathRoot   string
	AssetsDir       string
	NativesDir      string
	RamMB           int
	MinRamMB        int
	Width           int
	Height          int
	Fullscreen      bool
	WindowMode      string
	Wrapper         []string // validated argv prefix
	JavaPath        string
	MCVersion       string // plain Minecraft version, e.g. "1.20.1" (detail.ID may be a loader ID)
	JavaMajor       int    // required Java major version for --add-opens injection
	JVMArgs         []string
	Env             map[string]string
	AuthlibInjector string // verified authlib-injector JAR for Ely.by accounts
}

// BuildArguments constructs the full Java command line for launching Minecraft.
func BuildArguments(version metadata.VersionDetail, opts Options) ([]string, error) {
	var args []string

	// JVM args
	args = append(args, buildJvmArgs(version, opts)...)

	// Main class
	if version.MainClass == "" {
		return nil, fmt.Errorf("no main class in version metadata")
	}
	args = append(args, version.MainClass)

	// Game args
	args = append(args, buildGameArgs(version, opts)...)

	return args, nil
}

// BuildCommand constructs the executable and argv without invoking a shell.
// A wrapper is an optional executable followed by its fixed argv prefix.
func BuildCommand(javaPath string, javaArgs []string, wrapper []string) (string, []string, error) {
	if javaPath == "" {
		return "", nil, fmt.Errorf("java path is required")
	}
	if len(wrapper) == 0 {
		return javaPath, javaArgs, nil
	}
	if err := ValidateWrapper(wrapper); err != nil {
		return "", nil, err
	}
	args := append(append([]string{}, wrapper[1:]...), javaPath)
	return wrapper[0], append(args, javaArgs...), nil
}

// ParseArgumentString tokenizes a quoted argument string without invoking a shell.
func ParseArgumentString(value string) []string {
	return splitLegacyArguments(value)
}

// ParseAndValidateWrapper converts stored wrapper text into a safe argv prefix.
func ParseAndValidateWrapper(value string) ([]string, error) {
	wrapper := ParseArgumentString(value)
	if err := ValidateWrapper(wrapper); err != nil {
		return nil, err
	}
	return wrapper, nil
}

// ValidateWrapper rejects empty, traversal-style, and shell-interpreter wrappers.
func ValidateWrapper(wrapper []string) error {
	if len(wrapper) == 0 {
		return nil
	}
	for _, arg := range wrapper {
		if arg == "" || strings.ContainsRune(arg, 0) || strings.Contains(arg, "..") {
			return fmt.Errorf("invalid wrapper argument")
		}
	}
	executable := strings.ToLower(filepath.Base(strings.ReplaceAll(wrapper[0], `\`, `/`)))
	switch executable {
	case "cmd", "cmd.exe", "powershell", "powershell.exe", "pwsh", "pwsh.exe", "sh", "bash", "zsh", "fish":
		return fmt.Errorf("shell wrappers are not allowed")
	default:
		return nil
	}
}

// EnvironmentForGPU returns platform-specific process environment overrides.
func EnvironmentForGPU(preference string) map[string]string {
	if preference == "" || preference == "auto" {
		return nil
	}
	return gpuEnvironment(preference)
}

func buildJvmArgs(version metadata.VersionDetail, opts Options) []string {
	var args []string
	if opts.AuthlibInjector != "" {
		args = append(args, "-javaagent:"+opts.AuthlibInjector+"=https://authserver.ely.by")
	}

	// Memory
	if opts.MinRamMB > 0 {
		args = append(args, fmt.Sprintf("-Xms%dM", opts.MinRamMB))
	}
	if opts.RamMB > 0 {
		args = append(args, fmt.Sprintf("-Xmx%dM", opts.RamMB))
	}

	// Library path
	if opts.NativesDir != "" {
		args = append(args, fmt.Sprintf("-Djava.library.path=%s", opts.NativesDir))
	}

	// LWJGL2 loads natives through java.library.path; this flag is for modern LWJGL3.
	if version.Arguments != nil {
		args = append(args, fmt.Sprintf("-Dorg.lwjgl.librarypath=%s", opts.NativesDir))
	}

	// Language
	args = append(args, "-Duser.language=en", "-Duser.country=US")

	// Launcher branding
	args = append(args, "-Dlauncher.name=PlumeLauncher", "-Dlauncher.version=1.3.0")

	// Classpath
	if version.Arguments != nil && len(version.Arguments.JVM) > 0 {
		// Modern: use arguments.jvm from version metadata
		for _, arg := range version.Arguments.JVM {
			resolved := resolveArgument(arg, version, opts)
			args = append(args, resolved...)
		}
	} else {
		// Fallback: -cp <classpath>
		cp := buildClasspath(version, opts)
		args = append(args, "-cp", cp)
	}
	args = append(args, SanitizeJvmArgs(opts.JVMArgs)...)
	if strings.EqualFold(opts.WindowMode, "borderless") {
		args = append(args, "-Dorg.lwjgl.glfw.window.undecorated=true")
	}

	// Java module access for Minecraft launchers (same as Modrinth/official launcher)
	// Java 9+ requires explicit access to java.lang.reflect for the launcher bootstrap
	if opts.JavaMajor >= 9 {
		args = append(args, "--add-opens=java.base/java.lang.reflect=ALL-UNNAMED")
	}
	// Java 25+ requires JEP 512 support (jdk.internal.misc)
	if opts.JavaMajor >= 25 {
		args = append(args, "--add-opens=jdk.internal/jdk.internal.misc=ALL-UNNAMED")
	}

	return args
}

func buildGameArgs(version metadata.VersionDetail, opts Options) []string {
	var args []string

	if version.Arguments != nil && len(version.Arguments.Game) > 0 {
		for _, arg := range version.Arguments.Game {
			resolved := resolveArgument(arg, version, opts)
			args = append(args, resolved...)
		}
	} else if version.MinecraftArguments != nil {
		// Legacy arguments are space-separated and may contain quoted values.
		legacy := string(version.MinecraftArguments)
		var decodedLegacy string
		if err := json.Unmarshal(version.MinecraftArguments, &decodedLegacy); err == nil {
			legacy = decodedLegacy
		}
		for _, part := range splitLegacyArguments(legacy) {
			resolved := replaceVars(part, version, opts)
			args = append(args, resolved)
		}
	}
	// Legacy metadata occasionally omits required launcher arguments after inheritance.
	// Supply only absent values so modern metadata keeps its original command line.
	args = ensureGameOption(args, "--username", opts.PlayerName)
	args = ensureGameOption(args, "--version", version.ID)
	args = ensureGameOption(args, "--gameDir", opts.GameDir)
	args = ensureGameOption(args, "--assetsDir", opts.AssetsDir)
	args = ensureGameOption(args, "--assetIndex", version.AssetIndex.ID)
	args = ensureGameOption(args, "--uuid", opts.UUID)
	args = ensureGameOption(args, "--accessToken", opts.AccessToken)
	args = ensureGameOption(args, "--userType", mapUserType(opts.UserType))

	// Append resolution if not already present and > 0
	hasWidth := false
	for _, a := range args {
		if a == "--width" {
			hasWidth = true
			break
		}
	}
	if !hasWidth && opts.Width > 0 && opts.Height > 0 {
		args = append(args, "--width", fmt.Sprintf("%d", opts.Width), "--height", fmt.Sprintf("%d", opts.Height))
	}

	// Append fullscreen if requested
	hasFullscreen := false
	for _, a := range args {
		if a == "--fullscreen" {
			hasFullscreen = true
			break
		}
	}
	if !hasFullscreen && (opts.Fullscreen || strings.EqualFold(opts.WindowMode, "fullscreen")) {
		args = append(args, "--fullscreen")
	}

	return args
}

var unsafeJvmPrefixes = []string{
	"-agentlib",
	"-Xrunjdwp",
	"-Dcom.sun.management.jmxremote",
	"-Xdebug",
}

// SanitizeJvmArgs filters out dangerous JVM arguments that could enable remote debugging or agent injection.
func SanitizeJvmArgs(args []string) []string {
	var safe []string
	for _, arg := range args {
		blocked := false
		for _, prefix := range unsafeJvmPrefixes {
			if strings.HasPrefix(arg, prefix) {
				blocked = true
				break
			}
		}
		if !blocked {
			safe = append(safe, arg)
		}
	}
	return safe
}

func ensureGameOption(args []string, option, value string) []string {
	for i, arg := range args {
		if arg == option && i+1 < len(args) && args[i+1] != "" {
			return args
		}
	}
	return append(args, option, value)
}

func splitLegacyArguments(value string) []string {
	var args []string
	var current strings.Builder
	quoted := false
	escaped := false

	for _, r := range value {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}

func resolveArgument(arg metadata.Argument, version metadata.VersionDetail, opts Options) []string {
	values := metadata.ResolveArgument(arg, launchSystem(opts))
	for i := range values {
		values[i] = replaceVars(values[i], version, opts)
	}
	return values
}

func launchSystem(opts Options) metadata.SystemInfo {
	sys := metadata.CurrentSystem()
	if sys.Features == nil {
		sys.Features = make(map[string]bool)
	}
	sys.Features["has_custom_resolution"] = opts.Width > 0 && opts.Height > 0
	return sys
}

func replaceVars(s string, version metadata.VersionDetail, opts Options) string {
	vars := map[string]string{
		"${auth_player_name}":      opts.PlayerName,
		"${auth_uuid}":             opts.UUID,
		"${auth_access_token}":     opts.AccessToken,
		"${user_type}":             mapUserType(opts.UserType),
		"${user_properties}":       "{}",
		"${version_name}":          version.ID,
		"${game_directory}":        opts.GameDir,
		"${assets_root}":           opts.AssetsDir,
		"${assets_index_name}":     version.AssetIndex.ID,
		"${auth_xuid}":             "",
		"${clientid}":              "",
		"${version_type}":          "PlumeLauncher",
		"${natives_directory}":     opts.NativesDir,
		"${launcher_name}":         "PlumeLauncher",
		"${launcher_version}":      "1.3.0",
		"${classpath}":             buildClasspath(version, opts),
		"${library_directory}":     libraryDirectory(opts),
		"${classpath_separator}":   classpathSeparator(),
		"${resolution_width}":      fmt.Sprintf("%d", opts.Width),
		"${resolution_height}":     fmt.Sprintf("%d", opts.Height),
		"${quickPlayPath}":         "",
		"${quickPlaySingleplayer}": "",
		"${quickPlayMultiplayer}":  "",
		"${quickPlayRealms}":       "",
	}

	for k, v := range vars {
		s = strings.ReplaceAll(s, k, v)
	}
	return s
}

func mapUserType(userType string) string {
	switch userType {
	case "microsoft":
		return "msa"
	case "ely.by":
		return "mojang"
	default:
		return "legacy"
	}
}

func forgeStyleLaunch(version metadata.VersionDetail) bool {
	return version.MainClass == "cpw.mods.bootstraplauncher.BootstrapLauncher"
}

func classpathRoot(opts Options) string {
	root := opts.ClasspathRoot
	if root == "" {
		root = opts.GameDir
	}
	root, _ = filepath.Abs(root)
	return root
}

func libraryDirectory(opts Options) string {
	return filepath.Join(classpathRoot(opts), metadata.ResolveLibraryDir())
}

func classpathSeparator() string {
	if runtime.GOOS == "windows" {
		return ";"
	}
	return ":"
}

func buildClasspath(version metadata.VersionDetail, opts Options) string {
	var paths []string
	seen := map[string]struct{}{}
	add := func(p string) {
		if p == "" {
			return
		}
		if _, dup := seen[p]; dup {
			return
		}
		seen[p] = struct{}{}
		paths = append(paths, p)
	}

	root := classpathRoot(opts)
	// Loader metadata inherits the Minecraft client JAR from its base version.
	clientVersion := version.ID
	if version.Jar != "" {
		clientVersion = version.Jar
	}
	if !forgeStyleLaunch(version) {
		// Forge/NeoForge replace the vanilla client jar with a patched
		// generated library on the classpath; leaving vanilla there makes
		// modlauncher see two modules exporting the same packages.
		add(filepath.Join(root, "versions", clientVersion, clientVersion+".jar"))
	}

	// Add allowed runtime libraries. Generated loader artifacts (such as
	// Forge's patched client jar) can have a path without a download URL.
	libDir := metadata.ResolveLibraryDir()
	for _, lib := range version.Libraries {
		if !metadata.ShouldDownload(lib.Rules, launchSystem(opts)) {
			continue
		}
		if lib.Downloads == nil {
			continue
		}
		path := lib.Downloads.Artifact.Path
		if path == "" && lib.Downloads.Artifact.URL != "" {
			path = metadata.ResolveMavenPath(lib.Name)
		}
		if path == "" {
			continue
		}
		add(filepath.Join(root, libDir, path))
	}

	return strings.Join(paths, classpathSeparator())
}
