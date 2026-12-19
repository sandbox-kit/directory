package migrator

import (
	"errors"
	"path/filepath"
	"runtime"
)

var (
	bundledMigrationsPath    string
	bundledMigrationsPathErr error
)

func init() {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		bundledMigrationsPathErr = errors.New("migrator: resolve bundled migrations path")
		return
	}
	bundledMigrationsPath, bundledMigrationsPathErr = filepath.Abs(
		filepath.Join(filepath.Dir(file), "..", "migrations"),
	)
}

// BundledMigrationsPath returns the absolute path to libs/documentdb/migrations.
func BundledMigrationsPath() (string, error) {
	return bundledMigrationsPath, bundledMigrationsPathErr
}
