package database

import (
	"log"
)

// NewStore initializes and returns either a PostgresStore if a valid dbURL is provided,
// or falls back to an in-memory MemoryStore for development and lightweight usage.
func NewStore(dbURL string) Store {
	if dbURL != "" {
		pgStore, err := NewPostgresStore(dbURL)
		if err != nil {
			log.Printf("⚠️  PostgreSQL connection failed: %v (falling back to MemoryStore)", err)
		} else {
			log.Println("✅  Connected to PostgreSQL persistent storage engine")
			return pgStore
		}
	} else {
		log.Println("ℹ️  DATABASE_URL not set — starting with In-Memory engine (MemoryStore)")
	}
	return NewMemoryStore()
}
