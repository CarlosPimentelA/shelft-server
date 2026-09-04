package dto

type CreateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

type BookResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	StoragePath string `json:"storage_path"`
	PageCount   int    `json:"page_count"`
}
