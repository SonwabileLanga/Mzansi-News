package models

import (
	"time"
)

type Tag struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type TagCreateRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
}
