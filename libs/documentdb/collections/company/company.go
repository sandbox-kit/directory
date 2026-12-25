package company

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for company documents.
const CollectionName = "companies"

// Status represents a company's operational status.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusPivot    Status = "pivot"
)

// FundingRound represents a company's latest funding round.
type FundingRound string

const (
	FundingRoundPreSeed      FundingRound = "PRE_SEED"
	FundingRoundSeed         FundingRound = "SEED"
	FundingRoundSeriesA      FundingRound = "SERIES_A"
	FundingRoundSeriesB      FundingRound = "SERIES_B"
	FundingRoundSeriesC      FundingRound = "SERIES_C"
	FundingRoundSeriesD      FundingRound = "SERIES_D"
	FundingRoundSeriesE      FundingRound = "SERIES_E"
	FundingRoundSeriesF      FundingRound = "SERIES_F"
	FundingRoundSeriesG      FundingRound = "SERIES_G"
	FundingRoundSeriesH      FundingRound = "SERIES_H"
	FundingRoundSeriesI      FundingRound = "SERIES_I"
	FundingRoundSeriesJ      FundingRound = "SERIES_J"
	FundingRoundSeriesK      FundingRound = "SERIES_K"
	FundingRoundSeriesL      FundingRound = "SERIES_L"
	FundingRoundGrowth       FundingRound = "GROWTH"
	FundingRoundPublic       FundingRound = "PUBLIC"
	FundingRoundAcquired     FundingRound = "ACQUIRED"
	FundingRoundBootstrapped FundingRound = "BOOTSTRAPPED"
	FundingRoundUnknown      FundingRound = "UNKNOWN"
)

// Funding holds funding information for a company.
type Funding struct {
	IsBootstrapped bool         `bson:"is_bootstrapped" json:"is_bootstrapped"`
	FundingNotes   string       `bson:"funding_notes,omitempty" json:"funding_notes,omitempty"`
	Round          FundingRound `bson:"round" json:"round"`
}

// Company is a document in the companies collection.
// Collection validator is applied by libs/documentdb/migrations (see migrator package).
type Company struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Slug        string             `bson:"slug" json:"slug"`
	Description string             `bson:"description" json:"description"`
	LogoURL     string             `bson:"logo_url" json:"logo_url"`
	WebsiteURL  string             `bson:"website_url" json:"website_url"`
	DocsURL     string             `bson:"docs_url" json:"docs_url"`
	PricingURLs []string           `bson:"pricing_urls" json:"pricing_urls"`
	Status      Status             `bson:"status" json:"status"`
	Funding     Funding            `bson:"funding" json:"funding"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the companies collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the companies collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}
