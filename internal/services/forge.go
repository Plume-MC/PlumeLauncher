package services

import (
	"context"
	"errors"
	"fmt"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/metadata"
)

// loaderJavaUnsupportedError surfaces a loader/Java incompatibility instead of
// launching a pinned loader that is guaranteed to crash on this JDK.
func loaderJavaUnsupportedError(loader instances.LoaderType, javaMajor int) error {
	return NewIncompatibleError(fmt.Sprintf(
		"The selected %s loader does not support Java %d. Choose another loader version or Minecraft version.",
		loader, javaMajor,
	))
}

// effectiveJavaMajor is the Java major the instance will launch with:
// configured Java when valid, otherwise the best installed candidate.
func (s *HomeService) effectiveJavaMajor(inst *instances.Instance) int {
	required := java.RequiredJavaMajor(inst.MCVersion)
	defaults, err := instances.LoadConfig(s.DataRoot)
	if err != nil {
		defaults = s.Defaults
	}
	settings := instances.EffectiveSettings(*inst, defaults)
	if settings.JavaPath != "" {
		if info, err := java.ValidateJavaPath(settings.JavaPath, required); err == nil && info != nil {
			if info.Major > required {
				return info.Major
			}
			return required
		}
	}
	if found, err := launchJavaCandidates(s.DataRoot, s.Defaults); err == nil {
		if sel, selErr := java.SelectJava(found, inst.MCVersion); selErr == nil && sel != nil && sel.Major > required {
			return sel.Major
		}
	}
	return required
}

// runLoaderProcessors runs verified Forge/NeoForge installer processors for
// an instance with the Java runtime selected for its Minecraft version.
func (s *HomeService) runLoaderProcessors(ctx context.Context, inst *instances.Instance) error {
	if inst.Loader != instances.LoaderForge && inst.Loader != instances.LoaderNeoForge {
		return nil
	}
	defaults, err := instances.LoadConfig(s.DataRoot)
	if err != nil {
		defaults = s.Defaults
	}
	settings := instances.EffectiveSettings(*inst, defaults)
	javaPath := settings.JavaPath
	if javaPath == "" {
		if found, scanErr := launchJavaCandidates(s.DataRoot, s.Defaults); scanErr == nil {
			if sel, selErr := java.SelectJava(found, inst.MCVersion); selErr == nil {
				javaPath = sel.Path
			}
		}
	}
	if javaPath == "" {
		return errors.New("a Java runtime is required to run loader installer processors")
	}
	return s.runLoaderProcessorsWithJava(ctx, inst, javaPath)
}

func (s *HomeService) runLoaderProcessorsWithJava(ctx context.Context, inst *instances.Instance, javaPath string) error {
	if inst.Loader != instances.LoaderForge && inst.Loader != instances.LoaderNeoForge {
		return nil
	}
	return metadata.NewClient(s.DataRoot).RunClientProcessors(ctx, string(inst.Loader), inst.MCVersion, inst.LoaderVersion, javaPath)
}
