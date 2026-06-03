package models

import "time"

type Post struct {
    ID         int
    UserID     int
    Title      string
    Content    string
    Categories []Category
    Likes      int
    Dislikes   int
    CreatedAt  time.Time
}