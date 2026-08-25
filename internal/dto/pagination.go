package dto

type PaginationResponse struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedUserBooksResponse struct {
	Data       []UserBookResponse `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}
