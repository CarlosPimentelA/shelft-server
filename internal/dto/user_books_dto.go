package dto

import "time"

type UserBookResponse struct {
	ID          string    `json:"id"`
	BookId      string    `json:"book_id"`
	CurrentPage int       `json:"current_page"`
	IsFavorite  bool      `json:"is_favorite"`
	LastOpened  time.Time `json:"last_opened"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
}

type UserBookSignUrlResponse struct {
	ID          string    `json:"id"`
	BookId      string    `json:"book_id"`
	CurrentPage int       `json:"current_page"`
	IsFavorite  bool      `json:"is_favorite"`
	LastOpened  time.Time `json:"last_opened"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
	ReadUrl     string    `json:"read_url"`
}

type UpdateProgressRequest struct {
	CurrentPage int `json:"current_page"`
}

type UpdateProgressResponse struct {
	CurrentPage int `json:"current_page"`
}

type UpdateFavoriteResponse struct {
	IsFavorite bool `json:"is_favorite"`
}
