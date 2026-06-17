# Forum

A web forum application built with Go, SQLite, HTML, CSS, and Docker.

The application allows users to communicate through posts and comments, organize discussions using categories, and interact through likes and dislikes.

## Features

### Authentication

Users can:

- Register an account
- Log in and create a session
- Log out
- Access protected features after authentication

Sessions are managed using cookies and stored in SQLite.

Passwords are securely stored in the database.

---

### Posts and Comments

Registered users can:

- Create posts
- Comment on posts
- View posts and comments

All posts and comments are visible to both registered and non-registered users.

---

### Categories

Posts can be associated with categories.

Users can filter posts based on categories.

---

### Reactions

Users can interact with content through:

- Like posts
- Dislike posts
- Like comments
- Dislike comments

Reaction counts are visible to all users.

---

### Post Filtering

Authenticated users can filter posts by:

- All posts
- Their own posts
- Posts they liked

---

## Technologies Used

- Go
- SQLite
- HTML
- CSS
- Docker

No frontend frameworks are used.

---

## Project Structure

```
forum/
│
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
│
├── internal/
│   ├── handlers/            # HTTP request handlers
│   ├── middleware/          # Authentication, logging, recovery
│   ├── models/              # Application data models
│   ├── database/            # SQLite setup and schema
│   ├── router/              # HTTP routes
│   ├── services/            # Service layer
│   └── utils/               # Helper utilities
│
├── templates/               # HTML templates
│
├── static/
│   └── css/                 # Stylesheets
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

---

## Requirements

Before running the project, install:

- Go
- Docker (optional)

---

## Running Locally

Clone the repository:

```bash
git clone https://learn.zone01kisumu.ke/git/vkimutai/forum

cd forum
```

Download dependencies:

```bash
go mod download
```

Run the application:

```bash
go run .
```

The server will start on:

```
http://localhost:8080
```

---

## Running With Docker

Build and start the application:

```bash
docker compose up --build
```

The application will be available at:

```
http://localhost:8080
```

To stop the application:

```bash
docker compose down
```

---

## Database

The application uses SQLite for data storage.

The schema is located at:

```
internal/database/schema.sql
```

The database manages:

- Users
- Sessions
- Posts
- Comments
- Categories
- Reactions

---

## Main Routes

| Route | Description |
|---|---|
| `/` | View all posts |
| `/register` | Create a new account |
| `/login` | Login |
| `/logout` | Logout |
| `/post/create` | Create a new post |
| `/post/{id}` | View a post and comments |
| `/profile/{id}` | View user profile |
| `/my-posts` | View posts created by the logged-in user |
| `/liked` | View posts liked by the logged-in user |

---

## Application Flow

The application follows a server-side rendered architecture:

```
Browser
   |
   v
Router
   |
   v
Middleware
   |
   v
Handlers
   |
   v
SQLite Database
   |
   v
HTML Templates
```

Requests are handled by Go handlers, which interact with the database and render HTML templates.

---

## Testing

Run tests with:

```bash
go test ./...
```

---

## Contributors

- Victor Rono
- Timothy Opango
- Meroline Lizlent
- Steve Omollo
- Michael Nyawade

---