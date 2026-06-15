package database

import (
    "testing"
    "time"
)

func TestInsertAndQueryUser(t *testing.T) {
    // use in-memory DB so tests don't touch forum.db
    db, err := InitDB(":memory:")
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    // insert
    _, err = db.Exec(
        `INSERT INTO users (email, username, password, created_at) VALUES (?, ?, ?, ?)`,
        "john@example.com", "johndoe", "secret", time.Now(),
    )
    if err != nil {
        t.Fatal(err)
    }

    // query
    var email string
    err = db.QueryRow(`SELECT email FROM users WHERE username = ?`, "johndoe").Scan(&email)
    if err != nil {
        t.Fatal(err)
    }

    if email != "john@example.com" {
        t.Errorf("expected john@example.com, got %s", email)
    }
}