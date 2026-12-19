package store

import (
	"libs/documentdb/collections/company"

	"go.mongodb.org/mongo-driver/mongo"
)

// Store groups typed collection accessors for a single database.
type Store struct {
	db *mongo.Database
}

// New creates a Store for db.
func New(db *mongo.Database) *Store {
	return &Store{db: db}
}

// DB returns the underlying database handle.
func (s *Store) DB() *mongo.Database {
	if s == nil {
		return nil
	}
	return s.db
}

// Company returns the companies collection accessor.
func (s *Store) Company() *company.Collection {
	return company.New(s.db)
}
