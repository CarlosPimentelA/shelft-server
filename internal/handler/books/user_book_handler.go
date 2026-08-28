package handler

import (
	"net/http"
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

func UpdateProgressFromBook(w http.ResponseWriter, r *http.Request, userID string) {
}

func ChangeToFavoriteBook(w http.ResponseWriter, r *http.Request, userID string) {
}
