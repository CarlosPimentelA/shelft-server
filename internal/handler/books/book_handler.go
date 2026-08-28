package handler

import (
	"encoding/json"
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
	defer r.Body.Close()

	var bookRequest dto.CreateBookRequest

	err := json.NewDecoder(r.Body).Decode(&bookRequest)

	if err != nil {
		http.Error(w, "JSON invalido: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err = h.service.AddBook(r.Context(), bookRequest, userID); err != nil {
		http.Error(w, "Error al crear el libro: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request, userID string) {
}
