package service

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for service documents.
const CollectionName = "services"

// Category represents a sandbox use-case category for a service.
type Category string

const (
	CategoryCodingAgent     Category = "coding_agent"
	CategoryCodeInterpreter Category = "code_interpreter"
	CategoryCIRunner        Category = "ci_runner"
	CategoryDevEnvironment  Category = "dev_environment"
	CategoryBrowser         Category = "browser"
	CategoryComputerUse     Category = "computer_use"
	CategoryRLEnvironment   Category = "rl_environment"
	CategoryGPU             Category = "gpu"
	CategoryAppPreview      Category = "app_preview"
	CategoryMobile          Category = "mobile"
	CategoryLinux           Category = "linux"
	CategoryMacOS           Category = "macos"
	CategoryWindows         Category = "windows"
	CategoryWasm            Category = "wasm"
	CategoryCustom          Category = "custom"
)

// Service is a product or service offered by a company in the services collection.
// Collection validator and indexes are applied by libs/documentdb/migrations.
type Service struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CompanyID   primitive.ObjectID `bson:"company_id" json:"company_id"`
	IsolationID primitive.ObjectID `bson:"isolation_id" json:"isolation_id"`
	Name        string             `bson:"name" json:"name"`
	Slug        string             `bson:"slug" json:"slug"`
	Description string             `bson:"description" json:"description"`
	Categories  []Category         `bson:"categories" json:"categories"`
	DocsURL     string             `bson:"docs_url" json:"docs_url"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the services collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the services collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}
