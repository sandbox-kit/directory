package price_tier

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for named tiers on a price sheet.
const CollectionName = "price_tiers"

// FeePeriod is how often a tier's base fee repeats.
type FeePeriod string

const (
	FeePeriodMonth   FeePeriod = "month"
	FeePeriodYear    FeePeriod = "year"
	FeePeriodOneTime FeePeriod = "one_time"
	FeePeriodNone    FeePeriod = "none"
	FeePeriodCustom FeePeriod = "custom"
)

// AllowanceResets is how an included allowance replenishes.
type AllowanceResets string

const (
	AllowanceResetsNever   AllowanceResets = "never"
	AllowanceResetsMonthly AllowanceResets = "monthly"
	AllowanceResetsYearly  AllowanceResets = "yearly"
	AllowanceResetsUnknown AllowanceResets = "unknown"
)

// Allowance is an included limit or bundle on a tier (concurrency, credits, caps).
// Required on each item: Kind, QuantityDisplay. Optional: BillingMeterID, Resets, IsHardLimit, Notes.
type Allowance struct {
	BillingMeterID  *primitive.ObjectID `bson:"billing_meter_id,omitempty" json:"billing_meter_id,omitempty"`
	Kind            string          `bson:"kind" json:"kind"`
	QuantityDisplay string          `bson:"quantity_display" json:"quantity_display"`
	Resets          AllowanceResets `bson:"resets,omitempty" json:"resets,omitempty"`
	IsHardLimit     *bool           `bson:"is_hard_limit,omitempty" json:"is_hard_limit,omitempty"`
	Notes           string          `bson:"notes,omitempty" json:"notes,omitempty"`
}

// PriceTier is a named tier (Hobby, Pro, Enterprise) on a service price sheet.
//
// Required: PriceSheetID, ServiceID, Name, SortOrder, FeeDisplay, FeePeriod,
// IsContactSales, Allowances (may be empty []), CreatedAt, UpdatedAt.
// Optional: Currency (defaults to sheet currency), Notes.
type PriceTier struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PriceSheetID   primitive.ObjectID `bson:"price_sheet_id" json:"price_sheet_id"`
	ServiceID      primitive.ObjectID `bson:"service_id" json:"service_id"`
	Name           string             `bson:"name" json:"name"`
	SortOrder      int                `bson:"sort_order" json:"sort_order"`
	FeeDisplay     string             `bson:"fee_display" json:"fee_display"`
	FeePeriod      FeePeriod          `bson:"fee_period" json:"fee_period"`
	IsContactSales bool               `bson:"is_contact_sales" json:"is_contact_sales"`
	Currency       string             `bson:"currency,omitempty" json:"currency,omitempty"`
	Allowances     []Allowance        `bson:"allowances" json:"allowances"`
	Notes          string             `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the price_tiers collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the price_tiers collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}