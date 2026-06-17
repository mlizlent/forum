package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var schemaSQL string

func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}

	// verify the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("could not ping database: %w", err)
	}

	// required — SQLite disables FK enforcement by default
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		return nil, fmt.Errorf("could not enable foreign keys: %w", err)
	}

	// load all 7 tables from schema.sql
	if err := RunSchema(db); err != nil {
		return nil, fmt.Errorf("could not run schema: %w", err)
	}

	return db, nil
}

func RunSchema(db *sql.DB) error {
	sqlToExec := schemaSQL
	if sqlToExec == "" {
		// try to read schema relative to module root
		p := filepath.Join("internal", "database", "schema.sql")
		b, err := os.ReadFile(p)
		if err != nil {
			// fallback to package-local schema path
			b2, err2 := os.ReadFile("schema.sql")
			if err2 != nil {
				return fmt.Errorf("could not read schema.sql: %w", err)
			}
			sqlToExec = string(b2)
		} else {
			sqlToExec = string(b)
		}
	}

	if _, err := db.Exec(sqlToExec); err != nil {
		return fmt.Errorf("could not execute schema: %w", err)
	}
	return nil
}
