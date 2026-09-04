package model

import "time"

type UserBook struct {
	Id          string    `json:"id"`
	UserId      string    `json:"user_id"`
	BookId      string    `json:"book_id"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
	CurrentPage int       `json:"current_page"`
	LastOpened  time.Time `json:"last_opened"`
	IsFavorite  bool      `json:"is_favorite"`
	CreatedAt   time.Time `json:"created_at"`
}
