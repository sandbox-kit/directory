package billing_model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for billing model catalog documents.
const CollectionName = "billing_models"

// BillingModel is a row in billing_models. Relations use _id; slug is stable for seed/ingest.
//
// Required: Slug, Summary, CatalogVersion, CreatedAt, UpdatedAt.
type BillingModel struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug           string             `bson:"slug" json:"slug"`
	Summary        string             `bson:"summary" json:"summary"`
	CatalogVersion int                `bson:"catalog_version" json:"catalog_version"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the billing_models collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the billing_models collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}