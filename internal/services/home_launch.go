package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"plumelauncher/internal/auth"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/launch"
	"plumelauncher/internal/metadata"
)

// preferExactJavaPath returns the configured Java path, unless an
// exact-required-major candidate exists, in which case it wins. The
// requirement remains a minimum: with no exact install the configured
// newer Java is used as-is.
func preferExactJavaPath(configured java.JavaInfo, mcVersion string, candidates []java.JavaInfo) string {
	if configured.Major == java.RequiredJavaMajor(mcVersion) {
		return configured.Path
	}
	if sel, err := java.SelectJava(candidates, mcVersion); err == nil && sel.Major == java.RequiredJavaMajor(mcVersion) {
		return sel.Path
	}
	return configured.Path
}

// loaderVersionFromDetailID extracts the effective loader version from a
// resolved detail ID ("fabric-loader-0.20.1-1.20.4"); "" when the ID does
// not carry one (e.g. vanilla version chains).
func loaderVersionFromDetailID(detailID string, inst *instances.Instance) string {
	// Forge/NeoForge installer IDs: "<mc>-forge-<ver>" or
	// "<mc>-neoforge-<ver>" (1.20.1 NeoForge uses the forge segment).
	if inst.Loader == instances.LoaderForge || inst.Loader == instances.LoaderNeoForge {
		if inst.Loader == instances.LoaderNeoForge {
			if strings.HasPrefix(detailID, "neoforge-") {
				return strings.TrimPrefix(detailID, "neoforge-")
			}
			// Legacy NeoForge 1.20.1 installer keeps the Forge id shape and
			// expects its loader version prefixed with the game version.
			if idx := strings.Index(detailID, "-forge-"); idx >= 0 {
				return inst.MCVersion + "-" + detailID[idx+len("-forge-"):]
			}
			if idx := strings.Index(detailID, "-neoforge-"); idx >= 0 {
				return detailID[idx+len("-neoforge-"):]
			}
			return ""
		}
		if idx := strings.Index(detailID, "-forge-"); idx >= 0 {
			return detailID[idx+len("-forge-"):]
		}
		return ""
	}
	v := strings.TrimPrefix(detailID, string(inst.Loader)+"-loader-")
	if v == detailID {
		return ""
	}
	if suffix := "-" + inst.MCVersion; strings.HasSuffix(v, suffix) {
		v = strings.TrimSuffix(v, suffix)
	}
	return v
}

// persistEffectiveLoaderVersion records a launch-time loader upgrade so
// later installs and launches converge on the version that was resolved.
func (s *HomeService) persistEffectiveLoaderVersion(inst *instances.Instance, effective string) {
	if effective == "" || effective == inst.LoaderVersion {
		return
	}
	if s.Logger != nil {
		s.Logger.Warn("loader upgraded for selected Java", "instanceId", inst.ID, "pinned", inst.LoaderVersion, "effective", effective)
	}
	if err := s.Instances.UpdateLoaderVersion(inst.ID, effective); err != nil {
		if s.Logger != nil {
			s.Logger.Warn("persist loader upgrade failed", "instanceId", inst.ID, "error", err.Error())
		}
		return
	}
	inst.LoaderVersion = effective
}

func (s *HomeService) LaunchInstance(id string) (err error) {
	inst, err := s.Instances.Get(id)
	if err != nil {
		return NewNotFoundError("Instance not found.")
	}
	if inst.State != instances.StateReady && inst.State != instances.StateStopped && inst.State != instances.StateCrashed {
		return NewConflictError("This instance is not ready. Install it first.")
	}
	emit(s.Events, EventLaunchState, LaunchStateEvent{InstanceID: id, State: "preparing"})
	defer func() {
		if err != nil {
			emit(s.Events, EventLaunchState, LaunchStateEvent{InstanceID: id, State: "failed", Error: err.Error()})
		}
	}()
	defaults, err := instances.LoadConfig(s.DataRoot)
	if err != nil {
		return NewInternalError("Unable to load launcher settings.")
	}
	settings := instances.EffectiveSettings(*inst, defaults)
	javaPath := settings.JavaPath
	if javaPath != "" {
		required := java.RequiredJavaMajor(inst.MCVersion)
		if cfgInfo, err := java.ValidateJavaPath(javaPath, required); err != nil {
			if info, checkErr := java.CheckJava(javaPath); checkErr == nil && info != nil {
				return NewIncompatibleError(fmt.Sprintf(
					"The configured Java (%d) does not work for Minecraft %s, which needs %d or newer. Pick another Java in Settings.",
					info.Major, inst.MCVersion, required,
				))
			}
			return NewIncompatibleError("The configured Java does not work. Pick another Java in Settings.")
		} else if cfgInfo.Major != required {
			// An exact-major install beats a newer configured default
			// when one exists (old LWJGL2 natives only load on JDK 8);
			// the newer Java stays when no exact install is present.
			if found, scanErr := launchJavaCandidates(s.DataRoot, s.Defaults); scanErr == nil {
				if p := preferExactJavaPath(*cfgInfo, inst.MCVersion, found); p != javaPath {
					if s.Logger != nil {
						s.Logger.Warn("prefer exact Java major over configured default", "instanceId", id, "configured", javaPath, "selected", p)
					}
					javaPath = p
				}
			}
		}
	} else {
		found, scanErr := launchJavaCandidates(s.DataRoot, s.Defaults)
		if scanErr != nil {
			return NewIncompatibleError("Unable to scan for Java installations.")
		}
		selected, selectErr := java.SelectJava(found, inst.MCVersion)
		if selectErr != nil {
			required := java.RequiredJavaMajor(inst.MCVersion)
			return NewIncompatibleError(fmt.Sprintf(
				"Java %d is required for Minecraft %s but was not found. Download it from Settings > Java, or install Java %d manually.",
				required, inst.MCVersion, required,
			))
		}
		javaPath = selected.Path
	}
	if inst.Loader == instances.LoaderForge || inst.Loader == instances.LoaderNeoForge {
		if procErr := s.runLoaderProcessorsWithJava(context.Background(), inst, javaPath); procErr != nil {
			return NewIntegrityError("Unable to prepare loader game files: " + procErr.Error())
		}
	}
	// Resolve the loader for the Java actually selected: a loader pinned
	// by an old modpack may bundle an ASM too old for a newer Java, in
	// which case a newer loader is resolved and persisted instead. The
	// JDK requirement stays a minimum; the user's Java is never changed.
	selectedMajor := java.RequiredJavaMajor(inst.MCVersion)
	if info, err := java.CheckJava(javaPath); err == nil && info != nil && info.Major > selectedMajor {
		selectedMajor = info.Major
	}
	detail, err := s.resolveInstanceDetailForJava(context.Background(), inst, selectedMajor)
	if err != nil {
		if errors.Is(err, metadata.ErrJavaUnsupported) {
			// Loader has no Java-compatible build for the selected runtime;
			// use the pinned loader and let Java report the real incompatibility
			// instead of blocking launch here.
			detail, err = s.resolveInstanceDetail(context.Background(), inst)
		}
		if err != nil {
			return NewUpstreamError("Unable to load version details. Check your connection and try again.")
		}
	}
	if detail != nil {
		s.persistEffectiveLoaderVersion(inst, loaderVersionFromDetailID(detail.ID, inst))
	}
	plan := metadata.ResolvePlan(*detail, metadata.CurrentSystem())
	if err := s.ensureArtifacts(id, inst, plan); err != nil {
		return err
	}
	if err := launch.ApplyGPUPreference(javaPath, settings.GPUPreference); err != nil && s.Logger != nil {
		s.Logger.Warn("apply GPU preference", "javaPath", javaPath, "preference", settings.GPUPreference, "error", err)
	}
	instanceDir, err := s.Instances.Dir(id)
	if err != nil {
		return NewNotFoundError("Unable to open the instance folder.")
	}
	nativesDir := filepath.Join(instanceDir, "natives")
	if err := os.RemoveAll(nativesDir); err != nil {
		return NewInternalError("Unable to prepare the instance folder.")
	}
	for _, library := range detail.Libraries {
		if !metadata.ShouldDownload(library.Rules, metadata.CurrentSystem()) {
			continue
		}
		nativePath, ok := metadata.ResolveNativePath(library, metadata.CurrentSystem())
		if !ok {
			continue
		}
		excludes := []string(nil)
		if library.Extract != nil {
			excludes = library.Extract.Exclude
		}
		if err := launch.ExtractNatives(filepath.Join(s.DataRoot, metadata.ResolveLibraryDir(), nativePath), nativesDir, excludes); err != nil {
			return NewIntegrityError("Unable to prepare game files. Try repairing the instance.")
		}
	}
	launcher := s.Launch
	if launcher == nil {
		launcher = &LaunchService{Registry: s.Registry}
	}
	if s.Accounts == nil {
		return NewInternalError("Something went wrong. Restart the launcher and try again.")
	}
	account, accessToken, err := s.Accounts.selectedAccount()
	if err != nil {
		return err
	}
	options := launch.Options{
		PlayerName:    account.Username,
		UUID:          account.UUID,
		AccessToken:   accessToken,
		UserType:      account.Type,
		VersionID:     id,
		MCVersion:     inst.MCVersion,
		GameDir:       filepath.Join(instanceDir, ".minecraft"),
		ClasspathRoot: s.DataRoot,
		AssetsDir:     filepath.Join(s.DataRoot, "assets"),
		NativesDir:    nativesDir,
		MinRamMB:      settings.MinRamMB,
		RamMB:         settings.MaxRamMB,
		Width:         settings.ResolutionW,
		Height:        settings.ResolutionH,
		WindowMode:    settings.WindowMode,
		JVMArgs:       launch.ParseArgumentString(settings.JVMArgs),
		Env:           launch.EnvironmentForGPU(settings.GPUPreference),
		JavaPath:      javaPath,
		JavaMajor:     selectedMajor,
	}
	options.Wrapper, err = launch.ParseAndValidateWrapper(settings.WrapperCommand)
	if err != nil {
		return NewValidationError("The wrapper command is invalid. Check Settings for the correct format.", "wrapper")
	}
	if needsAuthlibInjector(account.Type) {
		injector, err := auth.EnsureAuthlibInjector(context.Background(), filepath.Join(s.DataRoot, "cache"), nil)
		if err != nil {
			return NewIntegrityError("Unable to set up Ely.by login. Try repairing the instance.")
		}
		options.AuthlibInjector = injector
	}
	return launcher.Launch(*detail, options)
}

// needsAuthlibInjector reports whether the account type requires the
// Ely.by authlib-injector agent. Only Ely.by uses runtime injection;
// offline and Microsoft sessions launch without a Java agent.
func needsAuthlibInjector(accountType string) bool {
	return accountType == AccountTypeElyBy
}

func (s *HomeService) StopInstance(id string) error {
	launcher := s.Launch
	if launcher == nil {
		launcher = &LaunchService{Registry: s.Registry}
	}
	return launcher.Stop(id)
}
