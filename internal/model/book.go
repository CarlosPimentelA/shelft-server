package model

import "time"

type Book struct {
	Id          string    `json:"id"`
	Title       string    `json:"title"`
	Hash        string    `json:"hash"`
	Author      string    `json:"author"`
	PageCount   int       `json:"page_count"`
	StoragePath string    `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}
