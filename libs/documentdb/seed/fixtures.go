package seed

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed fixtures/manifest.json
var manifestJSON []byte

//go:embed fixtures/providers/*.json
var providerJSON embed.FS

type manifest struct {
	Version       int      `json:"version"`
	ProviderFiles []string `json:"provider_files"`
}

// LoadProviders reads manifest.json and embedded provider fixtures in manifest order (sorted by path).
func LoadProviders() ([]Provider, error) {
	var m manifest
	if err := json.Unmarshal(manifestJSON, &m); err != nil {
		return nil, fmt.Errorf("fixtures/manifest.json: %w", err)
	}
	if m.Version < 1 {
		return nil, fmt.Errorf("fixtures/manifest.json: invalid version %d", m.Version)
	}
	if len(m.ProviderFiles) == 0 {
		return nil, fmt.Errorf("fixtures/manifest.json: provider_files is empty")
	}

	paths := append([]string(nil), m.ProviderFiles...)
	sort.Strings(paths)

	out := make([]Provider, 0, len(paths))
	for _, path := range paths {
		raw, err := providerJSON.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		var p Provider
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if p.companySlug() == "" {
			return nil, fmt.Errorf("%s: company_slug required", path)
		}
		out = append(out, p)
	}
	return out, nil
}