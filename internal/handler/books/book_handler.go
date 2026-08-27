package handler

import (
	"net/http"
	"pdf-reader/internal/dto"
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

func (h *BookHandler) GetBookById(w http.ResponseWriter, r *http.Request, userID string) {
}

func (h *BookHandler) AddBook(w http.ResponseWriter, r *http.Request, userID string) {
	h.service.AddBook(r.Context(), dto.CreateBookRequest{}, userID)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request, userID string) {
}
