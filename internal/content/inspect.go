package content

import (
	"archive/zip"
	"encoding/json"
	"strings"
)

// inspectModJar fills mod identity fields from whichever metadata the jar
// carries (Fabric, Forge, or legacy Forge). Metadata that cannot be read
// leaves the fields blank rather than failing the whole scan.
func inspectModJar(path string, entry *Entry) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		entry.Valid = false
		entry.Issue = "unreadable jar"
		return
	}
	defer zr.Close()

	if data, ok := readZipEntry(&zr.Reader, "fabric.mod.json"); ok {
		var meta struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &meta) == nil && meta.ID != "" {
			entry.ModID, entry.ModName, entry.Version = meta.ID, meta.Name, meta.Version
			return
		}
	}

	if data, ok := readZipEntry(&zr.Reader, "META-INF/mods.toml"); ok {
		parseModsTOML(string(data), entry)
		if entry.ModID != "" {
			return
		}
	}

	if data, ok := readZipEntry(&zr.Reader, "mcmod.info"); ok {
		parseMCModInfo(data, entry)
	}
}

func readZipEntry(z *zip.Reader, name string) ([]byte, bool) {
	for _, f := range z.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, false
		}
		defer rc.Close()
		var buf strings.Builder
		tmp := make([]byte, 8192)
		for {
			n, err := rc.Read(tmp)
			if n > 0 {
				buf.Write(tmp[:n])
			}
			if err != nil {
				break
			}
		}
		return []byte(buf.String()), true
	}
	return nil, false
}

// parseModsTOML extracts the first [[mods]] entry's identity fields. It is
// deliberately a line scan, not a TOML parser: only three keys are read.
func parseModsTOML(text string, entry *Entry) {
	inMods := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[[") {
			if inMods {
				return
			}
			inMods = line == "[[mods]]"
			continue
		}
		if !inMods {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), "\"'")
		switch key {
		case "modId":
			if entry.ModID == "" {
				entry.ModID = value
			}
		case "displayName":
			if entry.ModName == "" {
				entry.ModName = value
			}
		case "version":
			if entry.Version == "" {
				entry.Version = value
			}
		}
	}
}

func parseMCModInfo(data []byte, entry *Entry) {
	type info struct {
		ModID   string `json:"modid"`
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	var list []info
	if json.Unmarshal(data, &list) == nil && len(list) > 0 {
		entry.ModID, entry.ModName, entry.Version = list[0].ModID, list[0].Name, list[0].Version
		return
	}
	var wrapped struct {
		ModList []info `json:"modList"`
	}
	if json.Unmarshal(data, &wrapped) == nil && len(wrapped.ModList) > 0 {
		first := wrapped.ModList[0]
		entry.ModID, entry.ModName, entry.Version = first.ModID, first.Name, first.Version
	}
}
