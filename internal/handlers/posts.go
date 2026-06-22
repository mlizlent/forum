package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"forum/internal/models"
)

func (h *Handler) HomeGET(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))

	var posts []models.Post
	var err error
	var activeFeed string
	var feedTitle string

	if category != "" {
		posts, err = h.getPostsByCategory(category)
		activeFeed = category
		feedTitle = "# " + category
	} else {
		posts, err = h.getAllPosts()
		activeFeed = "all"
		feedTitle = "All Posts"
	}

	if err != nil {
		log.Printf("error fetching posts: %v", err)
		posts = []models.Post{}
	}

	data := PageData{
		Title:               "Home",
		ActiveFeed:          activeFeed,
		FeedTitle:           feedTitle,
		Posts:               posts,
		RegistrationSuccess: r.URL.Query().Get("registered") == "true",
		LoginError:          r.URL.Query().Get("login_error") == "true",
		RegisterError:       r.URL.Query().Get("register_error"),
	}
	h.Render(w, r, "index", data)
}

// getPostCategories returns the category names attached to a post via the
// post_categories join table.
func (h *Handler) getPostCategories(postID int) ([]string, error) {
	rows, err := h.DB.Query(`
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	return categories, rows.Err()
}

func (h *Handler) getAllPosts() ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username, 
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'dislike'), 0) as dislikes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
			&post.AuthorName, &post.Likes, &post.Dislikes, &post.CommentCount)
		if err != nil {
			rows.Close()
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	for i := range posts {
		comments, err := h.getPostComments(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Comments = comments

		cats, err := h.getPostCategories(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Categories = cats
	}

	return posts, nil
}

func (h *Handler) getPostsByCategory(category string) ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username, 
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'dislike'), 0) as dislikes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		JOIN categories c ON pc.category_id = c.id
		WHERE c.name = ?
		ORDER BY p.created_at DESC
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
			&post.AuthorName, &post.Likes, &post.Dislikes, &post.CommentCount)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range posts {
		comments, err := h.getPostComments(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Comments = comments

		cats, err := h.getPostCategories(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Categories = cats
	}

	return posts, nil
}

func (h *Handler) getPostByID(postID int) (*models.Post, error) {
	var post models.Post

	err := h.DB.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'dislike'), 0) as dislikes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, postID).Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
		&post.AuthorName, &post.Likes, &post.Dislikes, &post.CommentCount)
	if err != nil {
		return nil, err
	}

	cats, err := h.getPostCategories(post.ID)
	if err != nil {
		return nil, err
	}
	post.Categories = cats

	return &post, nil
}

// createPost inserts the post, then links it to the given category by name
// via the post_categories join table.
func (h *Handler) createPost(userID int, title, content, category string) (*models.Post, error) {
	var categoryID int
	err := h.DB.QueryRow("SELECT id FROM categories WHERE name = ?", category).Scan(&categoryID)
	if err != nil {
		return nil, fmt.Errorf("invalid category %q: %w", category, err)
	}

	result, err := h.DB.Exec(
		"INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)",
		userID, title, content,
	)
	if err != nil {
		return nil, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	_, err = h.DB.Exec(
		"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
		postID, categoryID,
	)
	if err != nil {
		return nil, err
	}

	return h.getPostByID(int(postID))
}

func (h *Handler) CreatePostGET(w http.ResponseWriter, r *http.Request) {
	data := PageData{Title: "Create Post"}
	h.Render(w, r, "create_post", data)
}

func (h *Handler) CreatePostPOST(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	category := strings.TrimSpace(r.FormValue("categories")) // matches the actual form field name

	if title == "" || content == "" || category == "" {
		http.Error(w, "title, content, and category are required", http.StatusBadRequest)
		return
	}

	post, err := h.createPost(user.ID, title, content, category)
	if err != nil {
		log.Printf("error creating post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+fmt.Sprintf("%d", post.ID), http.StatusSeeOther)
}

func (h *Handler) PostGET(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	var postID int
	_, err := fmt.Sscanf(parts[2], "%d", &postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.getPostByID(postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		log.Printf("error fetching post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	comments, err := h.getPostComments(postID)
	if err != nil {
		log.Printf("error fetching comments: %v", err)
		comments = []map[string]interface{}{}
	}

	data := PageData{
		Title:    post.Title,
		Post:     post,
		Comments: comments,
	}

	h.Render(w, r, "post_detail", data)
}

func (h *Handler) ProfileGET(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	var userID int
	_, err := fmt.Sscanf(parts[2], "%d", &userID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var username string
	var email string
	var createdAt time.Time
	err = h.DB.QueryRow("SELECT id, username, email, created_at FROM users WHERE id = ?", userID).Scan(&userID, &username, &email, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		log.Printf("error fetching user: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	userPosts, postsErr := h.getUserPosts(userID)
	userComments, commentsErr := h.getUserComments(userID)
	likedPosts, likedErr := h.getLikedPosts(userID)

	if postsErr != nil {
		log.Printf("error fetching profile posts: %v", postsErr)
		userPosts = []models.Post{}
	}
	if commentsErr != nil {
		log.Printf("error fetching profile comments: %v", commentsErr)
		userComments = []map[string]interface{}{}
	}
	if likedErr != nil {
		log.Printf("error fetching profile liked posts: %v", likedErr)
		likedPosts = []models.Post{}
	}

	data := PageData{
		Title:      username + " Profile",
		Posts:      userPosts,
		Comments:   userComments,
		LikedPosts: likedPosts,
		ProfileUser: map[string]interface{}{
			"Username":       username,
			"Email":          email,
			"ProfilePicture": "",
			"CreatedAt":      createdAt,
		},
	}

	h.Render(w, r, "profile", data)
}

func (h *Handler) getUserComments(userID int) ([]map[string]interface{}, error) {
	rows, err := h.DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, p.title,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = c.id AND target_type = 'comment' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = c.id AND target_type = 'comment' AND type = 'dislike'), 0) as dislikes
		FROM comments c
		JOIN posts p ON c.post_id = p.id
		WHERE c.user_id = ?
		ORDER BY c.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id, postID, commentUserID int
		var likes, dislikes int
		var content, postTitle string
		var createdAt time.Time
		if err := rows.Scan(&id, &postID, &commentUserID, &content, &createdAt, &postTitle, &likes, &dislikes); err != nil {
			return nil, err
		}
		comments = append(comments, map[string]interface{}{
			"ID":        id,
			"PostID":    postID,
			"UserID":    commentUserID,
			"Content":   content,
			"PostTitle": postTitle,
			"Likes":     likes,
			"Dislikes":  dislikes,
			"CreatedAt": createdAt,
		})
	}

	return comments, rows.Err()
}

func (h *Handler) getUserPosts(userID int) ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'dislike'), 0) as dislikes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
			&post.AuthorName, &post.Likes, &post.Dislikes, &post.CommentCount)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range posts {
		comments, err := h.getPostComments(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Comments = comments

		cats, err := h.getPostCategories(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Categories = cats
	}

	return posts, nil
}

func (h *Handler) getLikedPosts(userID int) ([]models.Post, error) {
	rows, err := h.DB.Query(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'like'), 0) as likes,
		       COALESCE((SELECT COUNT(*) FROM reactions WHERE target_id = p.id AND target_type = 'post' AND type = 'dislike'), 0) as dislikes,
		       COALESCE((SELECT COUNT(*) FROM comments WHERE post_id = p.id), 0) as comments
		FROM reactions r
		JOIN posts p ON r.target_id = p.id
		JOIN users u ON p.user_id = u.id
		WHERE r.user_id = ?
		  AND r.target_type = 'post'
		  AND r.type = 'like'
		ORDER BY p.created_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
			&post.AuthorName,
			&post.Likes,
			&post.Dislikes,
			&post.CommentCount,
		)

		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range posts {
		comments, err := h.getPostComments(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Comments = comments

		cats, err := h.getPostCategories(posts[i].ID)
		if err != nil {
			return nil, err
		}
		posts[i].Categories = cats
	}

	return posts, nil
}

func (h *Handler) MyPostsGET(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	posts, err := h.getUserPosts(user.ID)
	if err != nil {
		log.Printf("error fetching my posts: %v", err)
		posts = []models.Post{}
	}

	data := PageData{
		Title:      "My Posts",
		ActiveFeed: "my-posts",
		FeedTitle:  "My Posts",
		Posts:      posts,
	}

	h.Render(w, r, "index", data)
}

func (h *Handler) LikedPostsGET(w http.ResponseWriter, r *http.Request) {
	user := h.GetUser(r)

	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	posts, err := h.getLikedPosts(user.ID)
	if err != nil {
		log.Printf("error fetching liked posts: %v", err)
		posts = []models.Post{}
	}

	data := PageData{
		Title:      "Liked Posts",
		ActiveFeed: "liked",
		FeedTitle:  "Liked Posts",
		Posts:      posts,
	}

	h.Render(w, r, "index", data)
}
