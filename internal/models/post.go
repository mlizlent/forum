package models

import "time"

type Post struct {
	ID           int
	UserID       int
	Title        string
	Content      string
	Categories   []string // Changed to []string for simplicity in template
	Likes        int
	Dislikes     int
	AuthorName   string
	CommentCount int
	Comments     []map[string]interface{}
	CreatedAt    time.Time
}