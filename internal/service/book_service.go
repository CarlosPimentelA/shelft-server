package service

import (
	"context"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"
	"pdf-reader/internal/repository"
	"pdf-reader/internal/storage"
	"time"

	"github.com/google/uuid"
)

type BookService struct {
	bookRepo     repository.BookRepository
	userBookRepo repository.UserBookRepository
	storage      storage.StorageClient
}

func NewBookService(bookRepo repository.BookRepository, userBookRepo repository.UserBookRepository, storage storage.StorageClient) *BookService {
	return &BookService{
		bookRepo:     bookRepo,
		userBookRepo: userBookRepo,
		storage:      storage,
	}
}

func (s *BookService) GetBooks(ctx context.Context) ([]model.Book, error) {
	books, err := s.bookRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	println("books")
	return books, nil
}

// Hacer refactor y sacar una funcion que me de una instancia del user book para evitar cumplir el DRY
func (s *BookService) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, userId string) error {

	// Verificar que el libro no exista en el storage
	existsBook, err := s.isBookInStorage(ctx, bookRequest)

	if err != nil {
		return err
	}

	if existsBook == true {
		// Obtener ID del libro
		bookId, err := s.bookRepo.GetBookIdByHash(ctx, bookRequest.Hash)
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
		s.userBookRepo.SaveUserBook(ctx, userBook)
	}

	// Obtener ID del libro
	bookId, err := s.bookRepo.GetBookIdByHash(ctx, bookRequest.Hash)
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
	s.bookRepo.AddBook(ctx, bookRequest, uuid.New().String())
	s.userBookRepo.SaveUserBook(ctx, userBook)

	return nil
}

func (s *BookService) isBookInStorage(ctx context.Context, bookRequest dto.CreateBookRequest) (bool, error) {
	return s.bookRepo.ExistsByHash(ctx, bookRequest.Hash)
}
