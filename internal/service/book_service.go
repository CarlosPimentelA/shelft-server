package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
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
func (s *BookService) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, userId string, file io.ReadSeeker) error {

	bookHash, err := getBookHash(file)
	if err != nil {
		return err
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("error reseteando archivo: %w", err)
	}

	// Verificar que el libro no exista en el storage
	existsBook, err := s.isBookInStorage(ctx, bookHash)

	if err != nil {
		return err
	}

	if existsBook == true {
		// Obtener ID del libro
		bookId, err := s.bookRepo.GetBookIdByHash(ctx, bookHash)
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
	bookId, err := s.bookRepo.GetBookIdByHash(ctx, bookHash)
	if err != nil {
		return err
	}

	// Crear una instancia del usuario para ese libro
	userBook := model.UserBook{
		UserId:     userId,
		BookId:     bookId,
		LastOpened: time.Now(),
	}

	id := uuid.New().String()
	// Guardar el libro
	// Guardar el userBook
	// Guardar el file
	s.storage.UploadFile(ctx, file, id)
	s.bookRepo.AddBook(ctx, bookRequest, id, bookHash)
	s.userBookRepo.SaveUserBook(ctx, userBook)

	return nil
}

func (s *BookService) isBookInStorage(ctx context.Context, hash string) (bool, error) {
	return s.bookRepo.ExistsByHash(ctx, hash)
}

func getBookHash(file io.Reader) (string, error) {
	hasher := sha256.New()

	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("error calculando hash: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
