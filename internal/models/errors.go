package models

type AppError struct {
    Code    int    // HTTP status code
    Message string // user-facing message
    Err     error  // original underlying error (nil if none)
}