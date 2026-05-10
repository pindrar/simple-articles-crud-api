package model

import "time"

// Article represents a row in the posts table.
type Article struct {
	ID          int       `db:"id"           json:"id"`
	Title       string    `db:"title"        json:"title"`
	Content     string    `db:"content"      json:"content"`
	Category    string    `db:"category"     json:"category"`
	CreatedDate time.Time `db:"created_date" json:"created_date"`
	UpdatedDate time.Time `db:"updated_date" json:"updated_date"`
	Status      string    `db:"status"       json:"status"`
}

// CreateArticleRequest is the request body for POST /article/.
type CreateArticleRequest struct {
	Title    string `json:"title"    validate:"required,min=20"`
	Content  string `json:"content"  validate:"required,min=200"`
	Category string `json:"category" validate:"required,min=3"`
	Status   string `json:"status"   validate:"required,oneof=Publish Draft Trash"`
}

// UpdateArticleRequest is the request body for PATCH /article/:id.
// All fields are optional; only non-nil fields will be updated.
type UpdateArticleRequest struct {
	Title    *string `json:"title"    validate:"omitempty,min=20"`
	Content  *string `json:"content"  validate:"omitempty,min=200"`
	Category *string `json:"category" validate:"omitempty,min=3"`
	Status   *string `json:"status"   validate:"omitempty,oneof=Publish Draft Trash"`
}

// ListResponse wraps a paginated article result.
type ListResponse struct {
	Limit    int       `json:"limit"`
	Offset   int       `json:"offset"`
	Total    int       `json:"total"`
	Articles []Article `json:"articles"`
}
