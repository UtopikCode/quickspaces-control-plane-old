// Package database provides database connection helpers and access to migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq" // register PostgreSQL driver
)

// Open opens a connection to the database.
// dsn should be a PostgreSQL connection string, e.g.:
// "postgres://user:password@localhost/dbname?sslmode=disable"
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}
