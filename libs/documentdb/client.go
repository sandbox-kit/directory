package documentdb

import (
	"context"
	"errors"
	"log"
	"time"

	"libs/documentdb/config"
	"libs/documentdb/store"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Client is the shared DocumentDB client for api, worker, and other apps.
type Client struct {
	mongo *mongo.Client
	cfg   *config.Config
}

// NewClient loads connection settings from the environment and connects.
func NewClient(ctx context.Context) (*Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	var hosts []string
	if addr := cfg.HostAddr(); addr != nil {
		hosts = []string{*addr}
	}

	auth := options.Credential{}
	if src := cfg.EffectiveAuthSource(); src != nil {
		auth.AuthSource = *src
	}
	if cfg.Username != nil {
		auth.Username = *cfg.Username
	}
	if cfg.Password != nil {
		auth.Password = *cfg.Password
	}

	clientOpts := options.Client().
		SetHosts(hosts).
		SetAuth(auth).
		SetServerSelectionTimeout(5 * time.Second)

	if cfg.RetryWrites != nil {
		clientOpts.SetRetryWrites(*cfg.RetryWrites)
	}
	if cfg.DirectConnection != nil {
		clientOpts.SetDirect(*cfg.DirectConnection)
	}
	if cfg.ReplicaSet != nil && *cfg.ReplicaSet != "" {
		clientOpts.SetReplicaSet(*cfg.ReplicaSet)
	}

	mongoClient, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Printf("documentdb connect: %v", err)
		return nil, err
	}

	return &Client{mongo: mongoClient, cfg: cfg}, nil
}

// Ping checks that the server is reachable.
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.mongo == nil {
		return errors.New("documentdb: client is not connected")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.mongo.Ping(ctx, readpref.Primary())
}

// Disconnect closes the driver connection pool.
func (c *Client) Disconnect(ctx context.Context) error {
	if c == nil || c.mongo == nil {
		return nil
	}
	return c.mongo.Disconnect(ctx)
}

// Config returns the config used to create the client.
func (c *Client) Config() *config.Config {
	if c == nil {
		return nil
	}
	return c.cfg
}

// Mongo exposes the underlying mongo-driver client for advanced use.
func (c *Client) Mongo() *mongo.Client {
	if c == nil {
		return nil
	}
	return c.mongo
}

// DB returns the configured database, or nil when Database is unset in config.
func (c *Client) DB() *mongo.Database {
	if c == nil || c.mongo == nil || c.cfg == nil || c.cfg.Database == nil || *c.cfg.Database == "" {
		return nil
	}
	return c.mongo.Database(*c.cfg.Database)
}

// Store returns typed collection accessors for the configured database.
func (c *Client) Store() (*store.Store, error) {
	db := c.DB()
	if db == nil {
		return nil, errors.New("documentdb: database not configured")
	}
	return store.New(db), nil
}
