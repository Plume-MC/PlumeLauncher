package services

import (
	"context"
	"errors"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/metadata"
)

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
