package seed

import (
	"context"
	"fmt"
	"time"

	"libs/documentdb/catalog"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CatalogSeeds is the embedded billing taxonomy used by Up and Validate.
type CatalogSeeds struct {
	Version    int
	Isolations []catalog.IsolationTagSeed
	Meters     []catalog.MeterSeed
	Models     []catalog.ModelSeed
}

// LoadCatalogSeeds reads isolation, meter, and model rows from ../catalog JSON.
func LoadCatalogSeeds() (CatalogSeeds, error) {
	tags, err := catalog.IsolationTagSeeds()
	if err != nil {
		return CatalogSeeds{}, err
	}
	meters, err := catalog.MeterSeeds()
	if err != nil {
		return CatalogSeeds{}, err
	}
	models, err := catalog.ModelSeeds()
	if err != nil {
		return CatalogSeeds{}, err
	}
	return CatalogSeeds{
		Version:    catalog.Version,
		Isolations: tags,
		Meters:     meters,
		Models:     models,
	}, nil
}

type catalogIDs struct {
	meters     map[string]primitive.ObjectID
	models     map[string]primitive.ObjectID
	isolations map[string]primitive.ObjectID
}

func insertCatalog(ctx context.Context, db *mongo.Database, cat CatalogSeeds) (catalogIDs, error) {
	meterIDs, err := insertMeters(ctx, db, cat.Meters, cat.Version)
	if err != nil {
		return catalogIDs{}, err
	}
	modelIDs, err := insertModels(ctx, db, cat.Models, cat.Version)
	if err != nil {
		return catalogIDs{}, err
	}
	isoIDs, err := insertIsolations(ctx, db, cat.Isolations)
	if err != nil {
		return catalogIDs{}, err
	}
	return catalogIDs{meters: meterIDs, models: modelIDs, isolations: isoIDs}, nil
}

func insertMeters(ctx context.Context, db *mongo.Database, meters []catalog.MeterSeed, catVer int) (map[string]primitive.ObjectID, error) {
	out := make(map[string]primitive.ObjectID, len(meters))
	now := time.Now().UTC()
	col := db.Collection("billing_meters")
	for _, m := range meters {
		id := objectIDFromKey("billing_meter", m.Slug)
		doc := bson.M{
			"_id":             id,
			"slug":            m.Slug,
			"summary":         m.Summary,
			"default_unit":    m.DefaultUnit,
			"catalog_version": catVer,
			"created_at":      now,
			"updated_at":      now,
		}
		if m.Label != "" {
			doc["label"] = m.Label
		}
		if _, err := col.InsertOne(ctx, doc); err != nil {
			return nil, fmt.Errorf("insert billing_meters slug=%s: %w", m.Slug, err)
		}
		out[m.Slug] = id
	}
	return out, nil
}

func insertModels(ctx context.Context, db *mongo.Database, models []catalog.ModelSeed, catVer int) (map[string]primitive.ObjectID, error) {
	out := make(map[string]primitive.ObjectID, len(models))
	now := time.Now().UTC()
	col := db.Collection("billing_models")
	for _, m := range models {
		id := objectIDFromKey("billing_model", m.Slug)
		doc := bson.M{
			"_id":             id,
			"slug":            m.Slug,
			"summary":         m.Summary,
			"catalog_version": catVer,
			"created_at":      now,
			"updated_at":      now,
		}
		if _, err := col.InsertOne(ctx, doc); err != nil {
			return nil, fmt.Errorf("insert billing_models slug=%s: %w", m.Slug, err)
		}
		out[m.Slug] = id
	}
	return out, nil
}

func insertIsolations(ctx context.Context, db *mongo.Database, tags []catalog.IsolationTagSeed) (map[string]primitive.ObjectID, error) {
	out := make(map[string]primitive.ObjectID, len(tags))
	now := time.Now().UTC()
	col := db.Collection("isolations")
	for _, t := range tags {
		id := objectIDFromKey("isolation", t.ID)
		doc := bson.M{
			"_id":               id,
			"slug":              t.ID,
			"name":              t.Name,
			"summary":           t.Summary,
			"boundary_types":    append([]string(nil), t.BoundaryTypes...),
			"layers":            append([]string(nil), t.Layers...),
			"guest_kernel":      t.GuestKernel,
			"hardware_enforced": t.HardwareEnforced,
			"created_at":        now,
			"updated_at":        now,
		}
		if _, err := col.InsertOne(ctx, doc); err != nil {
			return nil, fmt.Errorf("insert isolations slug=%s: %w", t.ID, err)
		}
		out[t.ID] = id
	}
	return out, nil
}