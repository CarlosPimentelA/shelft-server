package dto

// hash que viene en el request es cuestionable,
// mas a futuro hacer verificacion mediante abstraccion del storage en el backend
type CreateBookRequest struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	StoragePath string `json:"storage_path"`
	Hash        string `json:"hash"`
	PageCount   int    `json:"page_count"`
}

type BookResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	StoragePath string `json:"storage_path"`
	PageCount   int    `json:"page_count"`
}
