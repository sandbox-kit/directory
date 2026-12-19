package migrator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundledMigrationsPath(t *testing.T) {
	dir, err := BundledMigrationsPath()
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(dir) {
		t.Fatalf("expected absolute path, got %q", dir)
	}
	if !strings.HasSuffix(filepath.Base(dir), "migrations") {
		t.Fatalf("unexpected path %q", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".up.json") {
			return
		}
	}
	t.Fatal("expected at least one .up.json migration")
}
