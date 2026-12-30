package services

import (
	"context"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/logging"
	"plumelauncher/internal/metadata"
)

// HomeService exposes instance actions in terms of persisted instance IDs.
// The frontend never constructs artifact plans or launch command arguments.
type HomeService struct {
	DataRoot  string // canonical launcher data root
	Defaults  instances.LauncherDefaults
	Instances *instances.Manager
	Registry  *instances.Registry
	Launch    *LaunchService
	Accounts  *AccountService
	Events    EventSink
	Logger    *logging.Logger
}

func (s *HomeService) ListInstances() ([]instances.Instance, error) {
	items, err := s.Instances.List()
	if err != nil {
		return nil, NewInternalError("Unable to list instances.")
	}
	return items, nil
}

// SupportedVersions returns stable releases listed by the selected metadata source.
func (s *HomeService) SupportedVersions(loader string) ([]string, error) {
	client := metadata.NewClient(s.DataRoot)
	if loader == "" || loader == "vanilla" {
		manifest, err := client.FetchManifest(context.Background())
		if err != nil {
			return nil, NewUpstreamError("Unable to load the version list. Check your connection and try again.")
		}
		versions := make([]string, 0, len(manifest.Versions))
		for _, version := range manifest.Versions {
			if version.Type == "release" {
				versions = append(versions, version.ID)
			}
		}
		return versions, nil
	}
	if loader == "forge" || loader == "neoforge" {
		var versions []string
		var err error
		if loader == "neoforge" {
			versions, err = client.NeoForgeGameVersions(context.Background())
		} else {
			versions, err = client.ForgeGameVersions(context.Background())
		}
		if err != nil {
			return nil, NewUpstreamError("Unable to load version details. Check your connection and try again.")
		}
		return versions, nil
	}
	if loader != "fabric" && loader != "quilt" && loader != "legacyfabric" {
		return nil, NewValidationError("Pick a valid loader.", "loader")
	}
	versions, err := client.SupportedLoaderVersions(context.Background(), loader)
	if err != nil {
		return nil, NewUpstreamError("Unable to load version details. Check your connection and try again.")
	}
	return versions, nil
}

// LoaderVersions returns versions of the selected Fabric or Quilt loader.
func (s *HomeService) LoaderVersions(loader, gameVersion string) ([]string, error) {
	if loader == "forge" || loader == "neoforge" {
		client := metadata.NewClient(s.DataRoot)
		var versions []string
		var err error
		if loader == "neoforge" {
			versions, err = client.NeoForgeLoaderVersions(context.Background(), gameVersion)
		} else {
			versions, err = client.ForgeLoaderVersions(context.Background(), gameVersion)
		}
		if err != nil {
			return nil, NewUpstreamError("Unable to load loader versions. Check your connection and try again.")
		}
		return versions, nil
	}
	if loader != "fabric" && loader != "quilt" && loader != "legacyfabric" {
		return nil, NewValidationError("Pick a valid loader.", "loader")
	}
	versions, err := metadata.NewClient(s.DataRoot).LoaderVersions(context.Background(), loader, gameVersion)
	if err != nil {
		return nil, NewUpstreamError("Unable to load loader versions. Check your connection and try again.")
	}
	return versions, nil
}

func (s *HomeService) CreateInstance(name, version, loader, loaderVersion string) (*instances.Instance, error) {
	loaderType, err := parseLoader(loader)
	if err != nil {
		return nil, err
	}
	if loaderType != instances.LoaderVanilla && loaderVersion == "" {
		return nil, NewValidationError("Pick a loader version.", "loaderVersion")
	}
	if name == "" {
		return nil, NewValidationError("Enter an instance name.", "name")
	}
	if version == "" {
		return nil, NewValidationError("Pick a Minecraft version.", "version")
	}
	inst, err := s.Instances.CreateWithLoaderVersion(name, version, loaderType, loaderVersion)
	if err != nil {
		return nil, NewInternalError("Unable to create the instance.")
	}
	return inst, nil
}

func (s *HomeService) DeleteInstance(id string) error {
	if s.Registry != nil && s.Registry.IsActive(id) {
		return NewConflictError("Stop the instance before deleting it.")
	}
	if err := s.Instances.Delete(id); err != nil {
		return NewNotFoundError("Instance not found.")
	}
	return nil
}

func parseLoader(value string) (instances.LoaderType, error) {
	switch value {
	case "", "vanilla":
		return instances.LoaderVanilla, nil
	case "fabric":
		return instances.LoaderFabric, nil
	case "quilt":
		return instances.LoaderQuilt, nil
	case "legacyfabric":
		return instances.LoaderLegacyFabric, nil
	case "forge":
		return instances.LoaderForge, nil
	case "neoforge":
		return instances.LoaderNeoForge, nil
	default:
		return "", NewValidationError("Pick a valid loader.", "loader")
	}
}

func (s *HomeService) resolveInstanceDetail(ctx context.Context, inst *instances.Instance) (*metadata.VersionDetail, error) {
	return s.resolveInstanceDetailForJava(ctx, inst, 0)
}

// resolveInstanceDetailForJava resolves with a Java-major floor: when the
// pinned loader bundle cannot run on javaMajor, the newest loader that can
// is resolved instead (see metadata.ResolveFabricForJava). javaMajor <= 0
// keeps the pinned loader exactly as before.
func (s *HomeService) resolveInstanceDetailForJava(ctx context.Context, inst *instances.Instance, javaMajor int) (*metadata.VersionDetail, error) {
	client := metadata.NewClient(s.DataRoot)
	var detail *metadata.VersionDetail
	var err error
	switch inst.Loader {
	case instances.LoaderFabric:
		detail, err = client.ResolveFabricForJava(ctx, inst.MCVersion, inst.LoaderVersion, javaMajor)
	case instances.LoaderQuilt:
		detail, err = client.ResolveQuiltForJava(ctx, inst.MCVersion, inst.LoaderVersion, javaMajor)
	case instances.LoaderLegacyFabric:
		detail, err = client.ResolveLegacyFabricForJava(ctx, inst.MCVersion, inst.LoaderVersion, javaMajor)
	case instances.LoaderForge:
		detail, err = client.ResolveForgeForJava(ctx, inst.MCVersion, inst.LoaderVersion, javaMajor)
	case instances.LoaderNeoForge:
		detail, err = client.ResolveNeoForgeForJava(ctx, inst.MCVersion, inst.LoaderVersion, javaMajor)
	default:
		detail, err = client.ResolveVersionChain(ctx, inst.MCVersion)
	}
	if err != nil || detail == nil || detail.AssetIndex.URL == "" {
		return detail, err
	}
	objects, err := client.FetchAssetObjects(ctx, detail.AssetIndex)
	if err != nil {
		return nil, err
	}
	detail.AssetIndex.Objects = objects
	return detail, nil
}
