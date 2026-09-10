package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/service"

	"github.com/jackc/pgx/v5"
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
	books, err := h.service.GetBooksFromUser(r.Context(), userID)
	if err != nil {
		log.Printf("failed to get books: userId=%s err=%v", userID, err)
		http.Error(w, "failed to get books", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(books); err != nil {
		log.Printf("failed to encode books response: %v", err)
	}
}

func (h *BookHandler) GetBookById(w http.ResponseWriter, r *http.Request, userID string) {
	userBook, err := h.service.GetBookById(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) { // o tu error propio de "not found"
			http.Error(w, "book not found", http.StatusNotFound)
			return
		}
		log.Printf("failed to get book: id=%s userId=%s err=%v", r.PathValue("id"), userID, err)
		http.Error(w, "failed to get book", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(userBook); err != nil {
		log.Printf("failed to encode book response: %v", err)
	}
}

func (h *BookHandler) AddBook(w http.ResponseWriter, r *http.Request, userID string) {

	r.Body = http.MaxBytesReader(w, r.Body, 150*1024*1024)
	defer r.Body.Close()

	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB en memoria, resto a disco temporal
		http.Error(w, "Formulario inválido o archivo demasiado grande", http.StatusBadRequest)
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	var bookRequest dto.CreateBookRequest
	if err := json.Unmarshal([]byte(r.FormValue("data")), &bookRequest); err != nil {
		http.Error(w, "JSON invalido: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Archivo no proporcionado", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if header.Header.Get("Content-Type") != "application/pdf" {
		http.Error(w, "Solo se permiten archivos PDF", http.StatusUnsupportedMediaType)
		return
	}

	err = h.service.AddBook(r.Context(), bookRequest, userID, file)
	if err != nil {
		log.Printf("error al crear libro para user %s: %v", userID, err)
		http.Error(w, "Error al crear el libro", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request, userID string) {
	if err := h.service.DeleteBook(r.Context(), r.PathValue("id"), userID); err != nil {
		http.Error(w, "failed to delete book", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BookHandler) ToggleFavorites(w http.ResponseWriter, r *http.Request, userID string) {
	favorite, err := h.service.ToggleFavorites(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "book not found", http.StatusNotFound)
			return
		}
		log.Printf("failed to toggle favorite: %v", err)
		http.Error(w, "failed to toggle favorite", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.UpdateFavoriteResponse{IsFavorite: favorite}); err != nil {
		log.Printf("failed to encode favorite response: %v", err)
	}
}

func (h *BookHandler) UpdateProgress(w http.ResponseWriter, r *http.Request, userID string) {
	var req dto.UpdateProgressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	err := h.service.UpdateProgress(r.Context(), userID, r.PathValue("id"), req.CurrentPage)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "book not found", http.StatusNotFound)
			return
		} else {
			http.Error(w, err.Error(), http.StatusBadRequest)
			log.Printf("failed to update progress: %v", err)
			http.Error(w, "failed to update progress", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
