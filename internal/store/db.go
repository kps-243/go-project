// Package store contient la couche de persistance (database/sql) de
// l'application : connexion à PostgreSQL et repositories.
package store

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schemaSQL string

// Open ouvre une connexion à la base PostgreSQL désignée par dsn et
// applique le schéma (idempotent grâce aux CREATE TABLE IF NOT EXISTS).
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("ouverture de la connexion: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connexion à la base: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("application du schéma: %w", err)
	}

	return db, nil
}
