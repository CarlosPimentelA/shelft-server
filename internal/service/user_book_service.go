package service

import (
	"pdf-reader/internal/repository"
)

type UserBookService struct {
	repo repository.UserBookRepository
}

func NewUserBookService(repo repository.UserBookRepository) *UserBookService {
	return &UserBookService{
		repo: repo,
	}
}
