# Forum API Endpoints

## Table of Contents
- [Authentication](#authentication)
- [Posts](#posts)
- [Comments](#comments)
- [Reactions](#reactions)
- [Filters](#filters)
- [Error Pages](#error-pages)

---

## Authentication

| Method | Path        | Access | Description                                      |
|--------|-------------|--------|--------------------------------------------------|
| GET    | `/register` | Public | Render the user registration form                |
| POST   | `/register` | Public | Submit registration (email, username, password)  |
| GET    | `/login`    | Public | Render the login form                            |
| POST   | `/login`    | Public | Validate credentials and create session cookie   |
| POST   | `/logout`   | Auth   | Invalidate session and clear cookie              |

### POST `/register` — Request Body
```
email    string  required
username string  required
password string  required
```

### POST `/register` — Responses
| Status | Meaning                          |
|--------|----------------------------------|
| 302    | Redirect to `/login` on success  |
| 400    | Missing or invalid fields        |
| 409    | Email already registered         |
| 500    | Internal server error            |

---

### POST `/login` — Request Body
```
email    string  required
password string  required
```

### POST `/login` — Responses
| Status | Meaning                        |
|--------|--------------------------------|
| 302    | Redirect to `/` on success     |
| 400    | Missing fields                 |
| 401    | Invalid email or password      |
| 500    | Internal server error          |

> Session is stored as an HTTP-only cookie (`session_token`) with an expiration date.

---

## Posts

| Method | Path             | Access | Description                                          |
|--------|------------------|--------|------------------------------------------------------|
| GET    | `/`              | Public | List all posts; accepts filter query params          |
| GET    | `/post/{id}`     | Public | View a single post and its comments                  |
| GET    | `/post/create`   | Auth   | Render the create-post form                          |
| POST   | `/post/create`   | Auth   | Submit a new post (title, content, categories)       |

### POST `/post/create` — Request Body
```
title      string        required
content    string        required
categories []string      required  (one or more category names)
```

### POST `/post/create` — Responses
| Status | Meaning                            |
|--------|------------------------------------|
| 302    | Redirect to `/post/{id}` on success|
| 400    | Missing or invalid fields          |
| 401    | User not authenticated             |
| 500    | Internal server error              |

---

## Comments

| Method | Path                    | Access | Description                        |
|--------|-------------------------|--------|------------------------------------|
| POST   | `/post/{id}/comment`    | Auth   | Add a comment to a specific post   |

### POST `/post/{id}/comment` — Request Body
```
content  string  required
```

### POST `/post/{id}/comment` — Responses
| Status | Meaning                           |
|--------|-----------------------------------|
| 302    | Redirect back to `/post/{id}`     |
| 400    | Empty or missing content          |
| 401    | User not authenticated            |
| 404    | Post not found                    |
| 500    | Internal server error             |

---

## Reactions

| Method | Path                    | Access | Description                            |
|--------|-------------------------|--------|----------------------------------------|
| POST   | `/post/{id}/react`      | Auth   | Like or dislike a post                 |
| POST   | `/comment/{id}/react`   | Auth   | Like or dislike a comment              |

### POST `/post/{id}/react` — Request Body
```
type  string  required  ("like" | "dislike")
```

### Reaction Logic
- Submitting the **same** reaction a second time **removes** it (toggle off).
- Submitting the **opposite** reaction **switches** it (like → dislike).

### Reaction Responses
| Status | Meaning                        |
|--------|--------------------------------|
| 302    | Redirect back to the post page |
| 400    | Invalid or missing `type`      |
| 401    | User not authenticated         |
| 404    | Post or comment not found      |
| 500    | Internal server error          |

---

## Filters

All filters are applied via query parameters on `GET /`.

| Query Param         | Value    | Access | Description                              |
|---------------------|----------|--------|------------------------------------------|
| `?category={name}`  | string   | Public | Show posts belonging to a category       |
| `?filter=my-posts`  | —        | Auth   | Show only the logged-in user's posts     |
| `?filter=liked`     | —        | Auth   | Show only posts the user has liked       |

### Examples
```
GET /?category=technology
GET /?filter=my-posts
GET /?filter=liked
GET /?category=general&filter=my-posts
```

> Unauthenticated users attempting `my-posts` or `liked` filters are redirected to `/login`.

---

## Error Pages

| Path   | HTTP Status | Description           |
|--------|-------------|-----------------------|
| `/400` | 400         | Bad Request           |
| `/401` | 401         | Unauthorized          |
| `/403` | 403         | Forbidden             |
| `/404` | 404         | Page Not Found        |
| `/500` | 500         | Internal Server Error |

> All unmatched routes return a `404` response rendered with the error template.

---

## Notes

### Session & Cookie
- Session cookie name: `session_token`
- Cookie flags: `HttpOnly`, `SameSite=Strict`
- Expiration: determined at login (e.g. 24 hours)
- Each user may only hold one active session at a time

### Route Method Enforcement
Since this project uses Go's `net/http` standard library, method checking is done inside each handler:
```go
if r.Method != http.MethodPost {
    http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
    return
}
```

### Path Parameters
Go's default `net/http` mux does not support `{id}` path params natively.  
Use a lightweight router (e.g. `gorilla/mux`) or parse the ID manually:
```go
// e.g. /post/42/comment → split path and extract "42"
parts := strings.Split(r.URL.Path, "/")
id := parts[2]
```

### Docker
All routes are served from a single Go binary exposed on port `8080` inside the container:
```
EXPOSE 8080
```