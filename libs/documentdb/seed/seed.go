package seed

import (
	"context"
	"errors"
	"fmt"
	"log"

	"libs/documentdb"
	"libs/documentdb/migrator"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Options controls seed behavior.
type Options struct {
	DryRun bool
}

func seedCollectionNames() []string {
	return []string{
		"meter_prices",
		"price_tiers",
		"service_price_sheets",
		"services",
		"companies",
		"isolations",
		"billing_meters",
		"billing_models",
	}
}

func loadValidatedFixtures() (CatalogSeeds, []Provider, error) {
	cat, err := LoadCatalogSeeds()
	if err != nil {
		return CatalogSeeds{}, nil, err
	}
	providers, err := LoadProviders()
	if err != nil {
		return CatalogSeeds{}, nil, err
	}
	if err := ValidateProviders(providers, cat); err != nil {
		return CatalogSeeds{}, nil, err
	}
	return cat, providers, nil
}

// Up validates fixtures, applies pending migrations, then inserts catalog and providers.
func Up(ctx context.Context, client *documentdb.Client, opts Options) error {
	cat, providers, err := loadValidatedFixtures()
	if err != nil {
		return err
	}

	if opts.DryRun {
		log.Printf(
			"seed dry-run: would migrate up, then insert catalog (%d isolations, %d meters, %d models) and %d service graph(s)",
			len(cat.Isolations), len(cat.Meters), len(cat.Models), len(providers),
		)
		return nil
	}

	if client == nil {
		return errors.New("seed: client is nil")
	}
	db := client.DB()
	if db == nil {
		return errors.New("documentdb: database not configured (set MONGODB_DATABASE)")
	}

	log.Printf("seed up: applying pending migrations")
	if err := migrator.ApplyPending(ctx, client); err != nil {
		return fmt.Errorf("seed up: migrate: %w", err)
	}

	catIDs, err := insertCatalog(ctx, db, cat)
	if err != nil {
		return err
	}

	if err := insertProviders(ctx, db, providers, catIDs); err != nil {
		return err
	}

	log.Printf(
		"seed up: catalog (%d isolations, %d meters, %d models) + %d service graph(s)",
		len(cat.Isolations), len(cat.Meters), len(cat.Models), len(providers),
	)
	return nil
}

// Down removes all data written by Up.
func Down(ctx context.Context, db *mongo.Database) error {
	names := seedCollectionNames()
	for _, name := range names {
		if _, err := db.Collection(name).DeleteMany(ctx, bson.M{}); err != nil {
			return fmt.Errorf("seed down: clear %s: %w", name, err)
		}
	}
	log.Printf("seed down: cleared %d collection(s)", len(names))
	return nil
}

// Validate loads fixtures and checks catalog references (no database).
func Validate() error {
	cat, providers, err := loadValidatedFixtures()
	if err != nil {
		return err
	}
	log.Printf("seed validate ok: %d provider fixture(s), billing catalog v%d", len(providers), cat.Version)
	return nil
}