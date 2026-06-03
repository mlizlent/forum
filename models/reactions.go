package models

type Reaction struct {
    ID         int
    UserID     int
    TargetID   int
    TargetType string  // "post" | "comment"
    Type       string  // "like" | "dislike"
}