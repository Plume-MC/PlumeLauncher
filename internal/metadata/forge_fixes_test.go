package metadata

import (
	"strings"
	"testing"
)

func TestResolveMavenPathSupportsClassifiersAndExt(t *testing.T) {
	cases := map[string]string{
		"de.oceanlabs.mcp:mcp_config:1.20.1-20230612.114412@zip":                 "de/oceanlabs/mcp/mcp_config/1.20.1-20230612.114412/mcp_config-1.20.1-20230612.114412.zip",
		"net.minecraftforge:installertools:1.4.1":                                "net/minecraftforge/installertools/1.4.1/installertools-1.4.1.jar",
		"net.minecraftforge:forge:1.20.1-47.4.32:client":                         "net/minecraftforge/forge/1.20.1-47.4.32/forge-1.20.1-47.4.32-client.jar",
		"net.minecraftforge:ForgeAutoRenamingTool:0.1.22:all":                    "net/minecraftforge/ForgeAutoRenamingTool/0.1.22/ForgeAutoRenamingTool-0.1.22-all.jar",
		"de.oceanlabs.mcp:mcp_config:1.20.1-20230612.114412:mappings@txt":        "de/oceanlabs/mcp/mcp_config/1.20.1-20230612.114412/mcp_config-1.20.1-20230612.114412-mappings.txt",
		"de.oceanlabs.mcp:mcp_config:1.20.1-20230612.114412:mappings-merged@txt": "de/oceanlabs/mcp/mcp_config/1.20.1-20230612.114412/mcp_config-1.20.1-20230612.114412-mappings-merged.txt",
	}
	for coord, want := range cases {
		if got := ResolveMavenPath(coord); got != want {
			t.Errorf("ResolveMavenPath(%q) = %q, want %q", coord, got, want)
		}
	}
	for _, bad := range []string{"", "a:b", "a:b:1:2:3", "a:b:1:..", "a:b:1@", "a:b:1@../x"} {
		if got := ResolveMavenPath(bad); got != "" {
			t.Errorf("ResolveMavenPath(%q) = %q, want empty", bad, got)
		}
	}
}

func TestResolveDataValueRejectsBadTokens(t *testing.T) {
	libRoot := "/data/libraries"
	extract := "/data/extract"
	got, err := resolveDataValue("[de.oceanlabs.mcp:mcp_config:1.20.1-20230612.114412@zip]", libRoot, extract)
	if err != nil || !strings.HasSuffix(got, "mcp_config-1.20.1-20230612.114412.zip") {
		t.Fatalf("zip token = %q, %v", got, err)
	}
	got, err = resolveDataValue("[net.minecraftforge:forge:1.20.1-47.4.32:client]", libRoot, extract)
	if err != nil || !strings.HasSuffix(got, "forge-1.20.1-47.4.32-client.jar") {
		t.Fatalf("client token = %q, %v", got, err)
	}
	if _, err := resolveDataValue("[bad:coord]", libRoot, extract); err == nil {
		t.Fatal("bad maven coordinate must be rejected")
	}
	if _, err := resolveDataValue("/data/../../etc/passwd", libRoot, extract); err == nil {
		t.Fatal("traversal data path must be rejected")
	}
}

func TestLegacyFabricUsesLegacyIntermediaryAndFabricLoaderHosts(t *testing.T) {
	source := loaderMetadata{
		Loader:       loaderArtifact{Maven: "net.fabricmc:fabric-loader:0.20.1", Version: "0.20.1"},
		Intermediary: loaderArtifact{Maven: "net.legacyfabric:intermediary:1.13.2", Version: "1.13.2"},
	}
	detail := loaderVersion("legacyfabric", "1.13.2", source, legacyFabricMavenURL)
	if len(detail.Libraries) != 2 {
		t.Fatalf("libraries = %d", len(detail.Libraries))
	}
	if !strings.HasPrefix(detail.Libraries[0].Downloads.Artifact.URL, fabricMavenURL) {
		t.Fatalf("fabric loader URL = %q", detail.Libraries[0].Downloads.Artifact.URL)
	}
	if !strings.HasPrefix(detail.Libraries[1].Downloads.Artifact.URL, legacyFabricMavenURL) {
		t.Fatalf("legacy intermediary URL = %q", detail.Libraries[1].Downloads.Artifact.URL)
	}
}
