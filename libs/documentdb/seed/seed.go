package seed

import (
	"context"
	"fmt"
	"log"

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

// Up inserts the full catalog and all provider fixtures on empty collections (run after migrate-up).
func Up(ctx context.Context, db *mongo.Database, opts Options) error {
	cat, err := LoadCatalogSeeds()
	if err != nil {
		return err
	}
	providers, err := LoadProviders()
	if err != nil {
		return err
	}
	if err := ValidateProviders(providers, cat); err != nil {
		return err
	}

	if opts.DryRun {
		log.Printf(
			"seed dry-run: would insert catalog (%d isolations, %d meters, %d models) and %d sandbox provider(s)",
			len(cat.Isolations), len(cat.Meters), len(cat.Models), len(providers),
		)
		return nil
	}

	if err := ensureCollectionsEmpty(ctx, db); err != nil {
		return err
	}

	catIDs, err := insertCatalog(ctx, db, cat)
	if err != nil {
		return err
	}

	for _, p := range providers {
		if err := insertProvider(ctx, db, p, catIDs); err != nil {
			return fmt.Errorf("provider %s: %w", p.companySlug(), err)
		}
	}

	log.Printf(
		"seed up: catalog (%d isolations, %d meters, %d models) + %d provider(s)",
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
	cat, err := LoadCatalogSeeds()
	if err != nil {
		return err
	}
	providers, err := LoadProviders()
	if err != nil {
		return err
	}
	if err := ValidateProviders(providers, cat); err != nil {
		return err
	}
	log.Printf("seed validate ok: %d provider fixture(s), billing catalog v%d", len(providers), cat.Version)
	return nil
}

func ensureCollectionsEmpty(ctx context.Context, db *mongo.Database) error {
	for _, name := range seedCollectionNames() {
		n, err := db.Collection(name).CountDocuments(ctx, bson.M{})
		if err != nil {
			return fmt.Errorf("seed: count %s: %w", name, err)
		}
		if n > 0 {
			return fmt.Errorf("seed: %s already has %d document(s); run seed down first", name, n)
		}
	}
	return nil
}