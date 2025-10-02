package models

import (
	"time"
)

type Comment struct {
	ID        int       `json:"id" db:"id"`
	PostID    int       `json:"post_id" db:"post_id"`
	UserID    int       `json:"user_id" db:"user_id"`
	ParentID  *int      `json:"parent_id" db:"parent_id"`
	Content   string    `json:"content" db:"content"`
	IsApproved bool     `json:"is_approved" db:"is_approved"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	
	// Related data
	User     *User      `json:"user,omitempty"`
	Replies  []Comment  `json:"replies,omitempty"`
}

type CommentCreateRequest struct {
	PostID   int    `json:"post_id" binding:"required"`
	ParentID *int   `json:"parent_id"`
	Content  string `json:"content" binding:"required,min=1"`
}

type CommentUpdateRequest struct {
	Content string `json:"content" binding:"required,min=1"`
}
