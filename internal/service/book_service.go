package service

import (
	"context"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"
	"pdf-reader/internal/repository"
	"time"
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

func (s *BookService) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, userId string) error {

	// Verificar que el libro no exista en el storage
	if isBookInStorage(bookRequest) == true {
		// Obtener ID del libro
		bookId, err := s.repo.GetBookIdByHash(ctx, bookRequest.Hash)
		if err != nil {
			return err
		}

		// Crear una instancia del usuario para ese libro
		userBook := model.UserBook{
			UserId:     userId,
			BookId:     bookId,
			LastOpened: time.Now(),
		}
		// Guardar el userBook
		println(userBook)
	}

	// Obtener ID del libro
	bookId, err := s.repo.GetBookIdByHash(ctx, bookRequest.Hash)
	if err != nil {
		return err
	}

	// Crear una instancia del usuario para ese libro
	userBook := model.UserBook{
		UserId:     userId,
		BookId:     bookId,
		LastOpened: time.Now(),
	}

	// Guardar el libro
	// Guardar el userBook
	s.repo.AddBook(ctx, bookRequest)
	println(userBook)

	return nil
}

func isBookInStorage(bookRequest dto.CreateBookRequest) bool {
	panic("unimplemented")
	return false
}
