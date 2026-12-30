package security

import "testing"

func TestValidateArtifactURLAllowsOfficialLoaderHosts(t *testing.T) {
	allowed := []string{
		"https://maven.minecraftforge.net/net/minecraftforge/forge/1.20.1-47.3.0/forge-1.20.1-47.3.0-installer.jar",
		"https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json",
		"https://maven.neoforged.net/releases/net/neoforged/neoforge/21.1.90/neoforge-21.1.90-installer.jar",
		"https://meta.legacyfabric.net/v2/versions/loader/1.8.9",
		"https://maven.legacyfabric.net/net/fabricmc/fabric-loader/0.16.9/fabric-loader-0.16.9.jar",
	}
	for _, raw := range allowed {
		if err := ValidateArtifactURL(raw); err != nil {
			t.Errorf("ValidateArtifactURL(%q) = %v, want allowed", raw, err)
		}
	}
	for _, raw := range []string{
		"https://evil.example/forge.jar",
		"https://files.minecraftforge.net.evil.example/promotions_slim.json",
		"http://maven.neoforged.net/neoforge.jar",
	} {
		if err := ValidateArtifactURL(raw); err == nil {
			t.Errorf("ValidateArtifactURL(%q) = nil, want rejected", raw)
		}
	}
}
