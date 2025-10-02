package models

import (
	"time"
)

type Post struct {
	ID            int       `json:"id" db:"id"`
	Title         string    `json:"title" db:"title"`
	Slug          string    `json:"slug" db:"slug"`
	Content       string    `json:"content" db:"content"`
	Excerpt       string    `json:"excerpt" db:"excerpt"`
	FeaturedImage string    `json:"featured_image" db:"featured_image"`
	AuthorID      int       `json:"author_id" db:"author_id"`
	CategoryID    *int      `json:"category_id" db:"category_id"`
	Status        string    `json:"status" db:"status"`
	PublishedAt   *time.Time `json:"published_at" db:"published_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
	
	// Related data
	Author   *User       `json:"author,omitempty"`
	Category *Category   `json:"category,omitempty"`
	Tags     []Tag       `json:"tags,omitempty"`
	Comments []Comment   `json:"comments,omitempty"`
}

type PostCreateRequest struct {
	Title         string `json:"title" binding:"required,min=1,max=255"`
	Content       string `json:"content" binding:"required"`
	Excerpt       string `json:"excerpt"`
	FeaturedImage string `json:"featured_image"`
	CategoryID    *int   `json:"category_id"`
	Tags          []int  `json:"tags"`
	Status        string `json:"status"`
}

type PostUpdateRequest struct {
	Title         string `json:"title" binding:"omitempty,min=1,max=255"`
	Content       string `json:"content"`
	Excerpt       string `json:"excerpt"`
	FeaturedImage string `json:"featured_image"`
	CategoryID    *int   `json:"category_id"`
	Tags          []int  `json:"tags"`
	Status        string `json:"status"`
}

type PostListResponse struct {
	Posts      []Post `json:"posts"`
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	TotalPages int    `json:"total_pages"`
}
