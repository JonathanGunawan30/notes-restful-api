package models

import (
	"time"

	_ "github.com/go-playground/validator/v10"
)

type NoteCreateRequest struct {
	Title   string `json:"title" validate:"required,max=255,min=2"`
	Content string `json:"content" validate:"required"`
}

type NoteUpdateRequest struct {
	Title   string `json:"title" validate:"required,max=255,min=2"`
	Content string `json:"content" validate:"required"`
}

type NoteResponse struct {
	Id        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
