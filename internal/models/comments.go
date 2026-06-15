package models

import "time"

type Comment struct {
    ID        int
    PostID    int
    UserID    int
    Content   string
    Likes     int
    Dislikes  int
    CreatedAt time.Time
}