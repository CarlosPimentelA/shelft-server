package handler

import (
	"net/http"
	"pdf-reader/internal/service"
)

type BookHandler struct {
	service service.BookService
}

func NewBookHandler(service *service.BookService) *BookHandler {
	return &BookHandler{
		service: *service,
	}
}

func (h *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request, userID string) {
	h.service.GetBooks(r.Context())
}

func GetBookById(w http.ResponseWriter, r *http.Request, userID string) {
}

func AddBook(w http.ResponseWriter, r *http.Request, userID string) {
}

func DeleteBook(w http.ResponseWriter, r *http.Request, userID string) {
}

func UpdateProgressFromBook(w http.ResponseWriter, r *http.Request, userID string) {
}

func ChangeToFavoriteBook(w http.ResponseWriter, r *http.Request, userID string) {
}
