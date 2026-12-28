package migrator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"libs/documentdb"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	mongodb "github.com/golang-migrate/migrate/v4/database/mongodb"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// sharedClientDriver wraps a migrate database driver but does not disconnect the
// underlying mongo.Client on Close (the documentdb.Client owns the connection).
type sharedClientDriver struct {
	database.Driver
}

func (sharedClientDriver) Close() error {
	return nil
}

// ApplyPending runs every migration above the stored revision.
func ApplyPending(ctx context.Context, db *documentdb.Client) error {
	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("migrator: ping database: %w", err)
	}
	m, err := openMigrator(db)
	if err != nil {
		return err
	}
	defer func() { _ = closeMigrator(m) }()
	return tolerateNoChange(m.Up())
}

// ApplyNext runs at most n migrations above the stored revision.
func ApplyNext(ctx context.Context, db *documentdb.Client, n int) error {
	if n < 1 {
		return fmt.Errorf("migrator: migration count must be at least 1, got %d", n)
	}
	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("migrator: ping database: %w", err)
	}
	m, err := openMigrator(db)
	if err != nil {
		return err
	}
	defer func() { _ = closeMigrator(m) }()
	return tolerateFewerPending(m.Steps(n))
}

// RollbackLast reverts the most recently applied migration.
func RollbackLast(ctx context.Context, db *documentdb.Client) error {
	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("migrator: ping database: %w", err)
	}
	m, err := openMigrator(db)
	if err != nil {
		return err
	}
	defer func() { _ = closeMigrator(m) }()
	return tolerateNoChange(m.Steps(-1))
}

// InspectState returns the revision stored in schema_migrations.
func InspectState(ctx context.Context, db *documentdb.Client) (State, error) {
	if err := db.Ping(ctx); err != nil {
		return State{}, fmt.Errorf("migrator: ping database: %w", err)
	}
	m, err := openMigrator(db)
	if err != nil {
		return State{}, err
	}
	defer func() { _ = closeMigrator(m) }()
	return readState(m)
}

func openMigrator(db *documentdb.Client) (*migrate.Migrate, error) {
	if db == nil {
		return nil, errors.New("migrator: documentdb client is nil")
	}

	cfg := db.Config()
	mongoClient := db.Mongo()
	if cfg == nil || mongoClient == nil || cfg.Database == nil || *cfg.Database == "" {
		return nil, errors.New("migrator: database not configured")
	}

	dbDriver, err := mongodb.WithInstance(mongoClient, &mongodb.Config{
		DatabaseName: *cfg.Database,
	})
	if err != nil {
		return nil, fmt.Errorf("migrator: database driver: %w", err)
	}

	migrationsPath, err := BundledMigrationsPath()
	if err != nil {
		return nil, err
	}
	sourceURL := "file://" + filepath.ToSlash(migrationsPath)

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "mongodb", sharedClientDriver{Driver: dbDriver})
	if err != nil {
		return nil, fmt.Errorf("migrator: open: %w", err)
	}
	return m, nil
}

func readState(m *migrate.Migrate) (State, error) {
	revision, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return State{Applied: false}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read migration state: %w", err)
	}
	return State{Applied: true, Revision: revision, Dirty: dirty}, nil
}

func tolerateNoChange(err error) error {
	if err != nil && errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}

// tolerateFewerPending ignores the errors Steps returns when fewer migrations
// than requested, or none, were pending.
func tolerateFewerPending(err error) error {
	var short migrate.ErrShortLimit
	// Compare directly: a wrapped os.ErrNotExist means the stored revision has
	// no migration file, which is a real failure.
	if errors.As(err, &short) || err == os.ErrNotExist {
		return nil
	}
	return tolerateNoChange(err)
}

func closeMigrator(m *migrate.Migrate) error {
	if m == nil {
		return nil
	}
	sourceErr, databaseErr := m.Close()
	return errors.Join(sourceErr, databaseErr)
}
