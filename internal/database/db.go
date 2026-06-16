package database

import (
    "database/sql"
    "fmt"
    "os"

    _ "github.com/mattn/go-sqlite3"
)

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
    schema, err := os.ReadFile("internal/database/schema.sql")
    if err != nil {
        return fmt.Errorf("could not read schema.sql: %w", err)
    }
    if _, err := db.Exec(string(schema)); err != nil {
        return fmt.Errorf("could not execute schema: %w", err)
    }
    return nil
}