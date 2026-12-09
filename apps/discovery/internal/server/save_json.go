package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const firecrawlOutputDir = "output"

func saveFirecrawlResult(v any) (string, error) {
	if err := os.MkdirAll(firecrawlOutputDir, 0o755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("firecrawl-%s.json", time.Now().UTC().Format("20060102T150405.000Z"))
	path := filepath.Join(firecrawlOutputDir, filename)

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}

	return path, nil
}