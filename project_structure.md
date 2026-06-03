```bash

This project structure is subject to adjustment before final product.

forum/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   │
│   ├── handlers/
│   │   ├── routes.go
│   │   ├── auth.go
│   │   ├── post.go
│   │   ├── comment.go
│   │   ├── reaction.go
│   │   └── filter.go
│   │
│   ├── services/
│   │   ├── auth_service.go
│   │   ├── post_service.go
│   │   ├── comment_service.go
│   │   ├── reaction_service.go
│   │   └── filter_service.go
│   │
│   ├── repositories/ # layer for SQL/database operations like SELECT, INSERT, DELETE you name it
│   │   ├── user_repository.go
│   │   ├── session_repository.go
│   │   ├── post_repository.go
│   │   ├── comment_repository.go
│   │   ├── category_repository.go
│   │   └── reaction_repository.go
│   │
│   ├── models/
│   │   ├── user.go
│   │   ├── session.go
│   │   ├── post.go
│   │   ├── comment.go
│   │   ├── category.go
│   │   └── reaction.go
│   │
│   ├── database/
│   │   ├── db.go
│   │   ├── schema.sql
│   │   └── migrations.go
│   │
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── logging.go
│   │   └── recovery.go
│   │
│   └── utils/
│       ├── password.go
│       ├── session.go
│       ├── validator.go
│       ├── errors.go
│       └── response.go
│
├── templates/
├── static/
├── tests/
├── Dockerfile
├── docker-compose.yml
├── README.md
└── go.mod
```