package content

import (
	"context"
	"encoding/json"
)

// VersionsBySHA1 resolves file SHA-1 hashes to Modrinth versions via
// /v2/version_files. Hashes are deduplicated and chunked.
func (c *ModrinthClient) VersionsBySHA1(ctx context.Context, hashes []string) (map[string]Version, error) {
	seen := map[string]bool{}
	unique := make([]string, 0, len(hashes))
	for _, h := range hashes {
		if h != "" && !seen[h] {
			seen[h] = true
			unique = append(unique, h)
		}
	}
	out := map[string]Version{}
	for start := 0; start < len(unique); start += 100 {
		end := start + 100
		if end > len(unique) {
			end = len(unique)
		}
		payload, err := json.Marshal(map[string]any{
			"hashes":    unique[start:end],
			"algorithm": "sha1",
		})
		if err != nil {
			return nil, err
		}
		var resp map[string]Version
		if err := c.requestJSON(ctx, "POST", c.endpoint("/version_files"), payload, &resp); err != nil {
			return nil, err
		}
		for hash, version := range resp {
			out[hash] = version
		}
	}
	return out, nil
}
