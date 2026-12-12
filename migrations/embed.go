package migrations

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

// embedMigrations bundles all *.sql files in this directory into the Go binary at compile time.
//
//go:embed *.sql
var embedMigrations embed.FS

// Run executes all pending SQL migrations against the provided database connection.
func Run(db *sql.DB) error {
	// Point goose to our embedded filesystem instead of looking for files on disk.
	goose.SetBaseFS(embedMigrations)

	// Configure SQL dialect rules for PostgreSQL.
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("goose set dialect: %w", err)
	}

	// Run all pending "Up" migrations in sequential timestamp order.
	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	return nil
}
