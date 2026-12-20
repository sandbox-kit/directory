package meter_price

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for unit prices per billing meter.
const CollectionName = "meter_prices"

// MeterPrice is a published unit rate for one meter on a service price sheet.
//
// Required: PriceSheetID, ServiceID, BillingMeterID, PriceDisplay, Unit, CreatedAt, UpdatedAt.
// Optional: PriceTierID (tier-specific rate), Variant (e.g. GPU SKU), Currency (defaults to sheet),
// AmountMinor (set Currency when populated), Notes.
type MeterPrice struct {
	ID             primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	PriceSheetID   primitive.ObjectID  `bson:"price_sheet_id" json:"price_sheet_id"`
	PriceTierID    *primitive.ObjectID `bson:"price_tier_id,omitempty" json:"price_tier_id,omitempty"`
	ServiceID      primitive.ObjectID  `bson:"service_id" json:"service_id"`
	BillingMeterID primitive.ObjectID  `bson:"billing_meter_id" json:"billing_meter_id"`
	Variant      string              `bson:"variant,omitempty" json:"variant,omitempty"`
	PriceDisplay string              `bson:"price_display" json:"price_display"`
	Unit         string              `bson:"unit" json:"unit"`
	Currency     string              `bson:"currency,omitempty" json:"currency,omitempty"`
	AmountMinor  *int64              `bson:"amount_minor,omitempty" json:"amount_minor,omitempty"`
	Notes        string              `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time           `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the meter_prices collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the meter_prices collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}