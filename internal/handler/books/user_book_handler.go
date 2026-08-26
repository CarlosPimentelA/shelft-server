package handler

import (
	"context"
	"net/http"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/service"
)

type UserBookHandler struct {
	service service.UserBookService
}

func NewUserBookHandler(service *service.UserBookService) *UserBookHandler {
	return &UserBookHandler{
		service: *service,
	}
}

func (h *UserBookHandler) GetUserBookHandler(w http.ResponseWriter, r *http.Request, userID string) {
	h.service.AddUserBook(context.Background(), dto.CreateBookRequest{})
}

func UpdateProgressFromBook(w http.ResponseWriter, r *http.Request, userID string) {
}

func ChangeToFavoriteBook(w http.ResponseWriter, r *http.Request, userID string) {
}
