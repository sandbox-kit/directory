package monitor

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for monitor documents.
const CollectionName = "monitors"

// Status is the state of the monitor in Firecrawl.
type Status string

const (
	StatusActive  Status = "active"
	StatusPaused  Status = "paused"
	StatusDeleted Status = "deleted"
)

// TargetType is the kind of Firecrawl monitor target.
type TargetType string

// TargetTypeSearch is the only target type the collection accepts so far.
const TargetTypeSearch TargetType = "search"

// SearchWindow is the recency filter applied to search results.
type SearchWindow string

const (
	SearchWindow5Minutes  SearchWindow = "5m"
	SearchWindow15Minutes SearchWindow = "15m"
	SearchWindow1Hour     SearchWindow = "1h"
	SearchWindow6Hours    SearchWindow = "6h"
	SearchWindow24Hours   SearchWindow = "24h"
	SearchWindow7Days     SearchWindow = "7d"
)

// WebhookEvent is a Firecrawl monitor event delivered to a webhook.
type WebhookEvent string

const (
	WebhookEventPage           WebhookEvent = "monitor.page"
	WebhookEventCheckCompleted WebhookEvent = "monitor.check.completed"
)

// Schedule controls how often the monitor runs.
type Schedule struct {
	// Cron is a numeric five-field expression; Firecrawl's minimum interval is 5 minutes.
	Cron string `bson:"cron" json:"cron"`
	// Timezone is "UTC" or an IANA Area/Location name.
	Timezone string `bson:"timezone" json:"timezone"`
}

// Target is a Firecrawl monitor target of type "search".
// IncludeDomains and ExcludeDomains are mutually exclusive.
type Target struct {
	// ID is an optional UUID; Firecrawl generates one when it is absent.
	ID           string       `bson:"id,omitempty" json:"id,omitempty"`
	Type         TargetType   `bson:"type" json:"type"`
	Queries      []string     `bson:"queries" json:"queries"`
	SearchWindow SearchWindow `bson:"searchWindow" json:"searchWindow"`
	// MaxResults caps results per check across all queries combined.
	MaxResults     int32    `bson:"maxResults" json:"maxResults"`
	IncludeDomains []string `bson:"includeDomains,omitempty" json:"includeDomains,omitempty"`
	ExcludeDomains []string `bson:"excludeDomains,omitempty" json:"excludeDomains,omitempty"`
}

// Webhook receives monitor events.
type Webhook struct {
	URL      string            `bson:"url" json:"url"`
	Headers  map[string]string `bson:"headers,omitempty" json:"headers,omitempty"`
	Metadata map[string]any    `bson:"metadata,omitempty" json:"metadata,omitempty"`
	Events   []WebhookEvent    `bson:"events" json:"events"`
}

// EmailNotification configures email alerts.
type EmailNotification struct {
	Enabled      bool     `bson:"enabled" json:"enabled"`
	Recipients   []string `bson:"recipients,omitempty" json:"recipients,omitempty"`
	IncludeDiffs bool     `bson:"includeDiffs" json:"includeDiffs"`
}

// SlackNotification configures Slack alerts. ChannelID is required when Enabled is true.
type SlackNotification struct {
	Enabled     bool   `bson:"enabled" json:"enabled"`
	ChannelID   string `bson:"channelId,omitempty" json:"channelId,omitempty"`
	ChannelName string `bson:"channelName,omitempty" json:"channelName,omitempty"`
}

// Notification holds at least one alert channel.
type Notification struct {
	Email *EmailNotification `bson:"email,omitempty" json:"email,omitempty"`
	Slack *SlackNotification `bson:"slack,omitempty" json:"slack,omitempty"`
}

// CheckSummary counts page results from a monitor check.
type CheckSummary struct {
	TotalPages int32 `bson:"totalPages" json:"totalPages"`
	Same       int32 `bson:"same" json:"same"`
	Changed    int32 `bson:"changed" json:"changed"`
	New        int32 `bson:"new" json:"new"`
	Removed    int32 `bson:"removed" json:"removed"`
	Error      int32 `bson:"error" json:"error"`
}

// Monitor is one Firecrawl monitor: its configuration and last known run state. Field names
// match the Firecrawl API, except SourceID, which holds Firecrawl's monitor id.
// Collection validator and indexes are applied by libs/documentdb/migrations.
type Monitor struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// SourceID is absent until the monitor has been created in Firecrawl.
	SourceID      string        `bson:"sourceId,omitempty" json:"sourceId,omitempty"`
	Name          string        `bson:"name" json:"name"`
	Schedule      Schedule      `bson:"schedule" json:"schedule"`
	Targets       []Target      `bson:"targets" json:"targets"`
	Goal          string        `bson:"goal" json:"goal"`
	JudgeEnabled  bool          `bson:"judgeEnabled" json:"judgeEnabled"`
	RetentionDays int32         `bson:"retentionDays" json:"retentionDays"`
	Webhook       *Webhook      `bson:"webhook,omitempty" json:"webhook,omitempty"`
	Notification  *Notification `bson:"notification,omitempty" json:"notification,omitempty"`
	Status        Status        `bson:"status" json:"status"`

	// Run state reported by Firecrawl; nil until synced or when Firecrawl returns null.
	NextRunAt                *time.Time    `bson:"nextRunAt,omitempty" json:"nextRunAt,omitempty"`
	LastRunAt                *time.Time    `bson:"lastRunAt,omitempty" json:"lastRunAt,omitempty"`
	CurrentCheckID           *string       `bson:"currentCheckId,omitempty" json:"currentCheckId,omitempty"`
	EstimatedCreditsPerMonth *int32        `bson:"estimatedCreditsPerMonth,omitempty" json:"estimatedCreditsPerMonth,omitempty"`
	LastCheckSummary         *CheckSummary `bson:"lastCheckSummary,omitempty" json:"lastCheckSummary,omitempty"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

// Collection provides typed access to the monitors collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the monitors collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}
