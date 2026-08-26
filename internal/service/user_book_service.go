package service

import (
	"context"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"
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

func (s *UserBookService) AddUserBook(ctx context.Context, userBook dto.CreateBookRequest) ([]model.Book, error) {
	err := s.repo.AddUserBook(ctx, userBook)
	if err != nil {
		return nil, err
	}
	println("books")
	return []model.Book{}, nil
}
