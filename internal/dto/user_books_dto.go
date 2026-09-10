package dto

import "time"

type UserBookResponse struct {
	ID          string    `json:"id"`
	BookId      string    `json:"book_id"`
	CurrentPage int       `json:"current_page"`
	IsFavorite  bool      `json:"isFavorite"`
	LastOpened  time.Time `json:"last_opened"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
}

type UserBookSignUrlResponse struct {
	ID          string    `json:"id"`
	BookId      string    `json:"book_id"`
	CurrentPage int       `json:"currentPage"`
	IsFavorite  bool      `json:"isFavorite"`
	LastOpened  time.Time `json:"last_opened"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
	ReadUrl     string    `json:"readUrl"`
}

type UpdateProgressRequest struct {
	CurrentPage int `json:"currentPage"`
}

type UpdateProgressResponse struct {
	CurrentPage int `json:"currentPage"`
}

type UpdateFavoriteResponse struct {
	IsFavorite bool `json:"isFavorite"`
}
