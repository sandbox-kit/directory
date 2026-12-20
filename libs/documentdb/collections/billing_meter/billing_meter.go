package billing_meter

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for billing meter catalog documents.
const CollectionName = "billing_meters"

// DefaultUnit is the usual billing unit for a meter kind.
type DefaultUnit string

const (
	UnitSecond   DefaultUnit = "second"
	UnitMinute   DefaultUnit = "minute"
	UnitHour     DefaultUnit = "hour"
	UnitGiB      DefaultUnit = "gib"
	UnitGB       DefaultUnit = "gb"
	UnitSlot     DefaultUnit = "slot"
	UnitSession  DefaultUnit = "session"
	UnitMonth    DefaultUnit = "month"
	UnitUnitless DefaultUnit = "unitless"
)

// BillingMeter is a row in billing_meters. Relations use _id; slug is stable for seed/ingest.
//
// Required: Slug, Summary, DefaultUnit, CatalogVersion, CreatedAt, UpdatedAt. Optional: Label.
type BillingMeter struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug           string             `bson:"slug" json:"slug"`
	Label          string             `bson:"label,omitempty" json:"label,omitempty"`
	Summary        string             `bson:"summary" json:"summary"`
	DefaultUnit    DefaultUnit        `bson:"default_unit" json:"default_unit"`
	CatalogVersion int                `bson:"catalog_version" json:"catalog_version"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the billing_meters collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the billing_meters collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}