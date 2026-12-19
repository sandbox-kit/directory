package service_price_sheet

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for per-service pricing snapshots.
const CollectionName = "service_price_sheets"

// Status is whether this sheet is the live view or historical.
type Status string

const (
	StatusActive   Status = "active"
	StatusArchived Status = "archived"
)

// ChargeBasis is how resource usage is converted into billable units.
type ChargeBasis string

const (
	ChargeBasisActualUse             ChargeBasis = "actual_use"
	ChargeBasisMaxRequestedAndActual ChargeBasis = "max_requested_and_actual"
	ChargeBasisReservedSize          ChargeBasis = "reserved_size"
	ChargeBasisUnknown               ChargeBasis = "unknown"
)

// BillingCycle is when invoices or charges are settled (optional on the sheet).
type BillingCycle string

const (
	BillingCycleMonthlyInArrears BillingCycle = "monthly_in_arrears"
	BillingCycleMonthlyInAdvance BillingCycle = "monthly_in_advance"
	BillingCycleAnnualInAdvance  BillingCycle = "annual_in_advance"
	BillingCyclePrepaid            BillingCycle = "prepaid"
	BillingCycleInvoice            BillingCycle = "invoice"
	BillingCycleUnknown            BillingCycle = "unknown"
)

// TriState is yes / no / unknown for lifecycle questions.
type TriState string

const (
	TriStateYes     TriState = "yes"
	TriStateNo      TriState = "no"
	TriStateUnknown TriState = "unknown"
)

// SessionStyle describes how long a billed unit typically lives.
type SessionStyle string

const (
	SessionStyleLongLived   SessionStyle = "long_lived"
	SessionStylePerSession  SessionStyle = "per_session"
	SessionStyleScaleToZero SessionStyle = "scale_to_zero"
	SessionStyleUnknown     SessionStyle = "unknown"
)

// Lifecycle documents when compute meters keep running.
// Required on every sheet; use unknown enum values when docs are silent.
type Lifecycle struct {
	SessionStyle       SessionStyle `bson:"session_style" json:"session_style"`
	ComputeWhileIdle   TriState     `bson:"compute_while_idle" json:"compute_while_idle"`
	ComputeWhilePaused TriState     `bson:"compute_while_paused" json:"compute_while_paused"`
	Notes              string       `bson:"notes,omitempty" json:"notes,omitempty"`
}

// CreditResets is how included credits replenish.
type CreditResets string

const (
	CreditResetsNever   CreditResets = "never"
	CreditResetsMonthly CreditResets = "monthly"
	CreditResetsYearly  CreditResets = "yearly"
	CreditResetsUnknown CreditResets = "unknown"
)

// CreditWhenEmpty is what happens after credits are exhausted.
type CreditWhenEmpty string

const (
	CreditWhenEmptyBlock       CreditWhenEmpty = "block"
	CreditWhenEmptyPayg        CreditWhenEmpty = "payg"
	CreditWhenEmptyInvoiceOnly CreditWhenEmpty = "invoice_only"
	CreditWhenEmptyUnknown     CreditWhenEmpty = "unknown"
)

// Credits describes free or included usage credits (optional on the sheet).
// When present, all fields are required.
type Credits struct {
	AmountDisplay string          `bson:"amount_display" json:"amount_display"`
	Resets        CreditResets    `bson:"resets" json:"resets"`
	WhenEmpty     CreditWhenEmpty `bson:"when_empty" json:"when_empty"`
}

// AddonPeriod is the billing period for an add-on fee.
type AddonPeriod string

const (
	AddonPeriodMonth   AddonPeriod = "month"
	AddonPeriodYear    AddonPeriod = "year"
	AddonPeriodOneTime AddonPeriod = "one_time"
	AddonPeriodCustom  AddonPeriod = "custom"
)

// Addon is an optional extra fee (concurrency pack, SSO, etc.) on the sheet.
type Addon struct {
	Name         string      `bson:"name" json:"name"`
	PriceDisplay string      `bson:"price_display" json:"price_display"`
	Period       AddonPeriod `bson:"period" json:"period"`
	Currency     string      `bson:"currency,omitempty" json:"currency,omitempty"`
	Notes        string      `bson:"notes,omitempty" json:"notes,omitempty"`
}

// ServicePriceSheet is pricing for one service.
// Currency on the sheet is the default for tiers, meter prices, and addons unless overridden.
//
// Required: ServiceID, Status, Currency, Summary, BillingModelIDs (≥1 billing_models._id),
// ChargeBasis, Lifecycle, CreatedAt, UpdatedAt.
// Optional: BillingCycle, Credits, Addons (omit when empty).
type ServicePriceSheet struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	ServiceID        primitive.ObjectID   `bson:"service_id" json:"service_id"`
	Status           Status               `bson:"status" json:"status"`
	Currency         string               `bson:"currency" json:"currency"`
	Summary          string               `bson:"summary" json:"summary"`
	BillingModelIDs  []primitive.ObjectID `bson:"billing_model_ids" json:"billing_model_ids"`
	ChargeBasis   ChargeBasis        `bson:"charge_basis" json:"charge_basis"`
	BillingCycle  *BillingCycle      `bson:"billing_cycle,omitempty" json:"billing_cycle,omitempty"`
	Lifecycle     Lifecycle          `bson:"lifecycle" json:"lifecycle"`
	Credits       *Credits           `bson:"credits,omitempty" json:"credits,omitempty"`
	Addons        []Addon            `bson:"addons,omitempty" json:"addons,omitempty"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the service_price_sheets collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the service_price_sheets collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}