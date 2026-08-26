package service

import (
	"context"
	"pdf-reader/internal/model"
	"pdf-reader/internal/repository"
)

type BookService struct {
	repo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) *BookService {
	return &BookService{
		repo: repo,
	}
}

func (s *BookService) GetBooks(ctx context.Context) ([]model.Book, error) {
	books, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	println("books")
	return books, nil
}
