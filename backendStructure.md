        forum/
        ├── main.go
        ├── Dockerfile
        ├── go.mod
        ├── go.sum
        ├── database/
        │   ├── db.go
        │   └── schema.sql
        ├── handlers/
        │   ├── auth.go
        │   ├── posts.go
        │   ├── comments.go
        │   ├── reactions.go
        │   └── errors.go
        ├── middleware/
        │   └── auth.go
        ├── models/
        │   ├── user.go
        │   ├── post.go
        │   ├── comment.go
        │   ├── reaction.go
        │   └── category.go
        ├── repository/
        │   ├── user_repo.go
        │   ├── post_repo.go
        │   ├── comment_repo.go
        │   ├── reaction_repo.go
        │   └── category_repo.go
        ├── utils/
        │   ├── session.go
        │   └── validator.go
        ├── static/
        └── templates/