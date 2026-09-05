package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"
	"pdf-reader/internal/repository"
	"pdf-reader/internal/storage"
	"time"

	"github.com/google/uuid"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	pdfmodel "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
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

func (s *BookService) GetBooksFromUser(ctx context.Context, userId string) ([]dto.UserBookResponse, error) {
	books, err := s.userBookRepo.GetAllBooksFromUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	userBooks := make([]dto.UserBookResponse, 0, len(books))

	for _, book := range books {
		userBooks = append(userBooks, dto.UserBookResponse{
			ID:          book.Id,
			BookId:      book.BookId,
			CurrentPage: book.CurrentPage,
			IsFavorite:  book.IsFavorite,
			LastOpened:  book.LastOpened,
			Title:       book.Title,
			Author:      book.Author,
			PageCount:   book.PageCount,
		})
	}

	return userBooks, nil
}

// Hacer refactor y sacar una funcion que me de una instancia del user book para evitar cumplir el DRY
func (s *BookService) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, userId string, file io.ReadSeeker) error {

	bookHash, err := getBookHash(file)

	if err != nil {
		return err
	}

	storagePath := generateS3Key(userId, bookHash, bookRequest.Title)

	pageCount, err := getPageCount(file)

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
	bookId := uuid.New().String()

	// Crear una instancia del usuario para ese libro
	userBook := model.UserBook{
		UserId:     userId,
		BookId:     bookId,
		LastOpened: time.Now(),
	}

	// Guardar el libro
	// Guardar el userBook
	// Guardar el file
	s.storage.UploadFile(ctx, file, storagePath)
	s.bookRepo.AddBook(ctx, bookRequest, bookId, bookHash, pageCount, storagePath)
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

func generateS3Key(userID, hash, filename string) string {
	ext := filepath.Ext(filename) // .pdf
	return fmt.Sprintf("books/%s/%s%s", userID, hash, ext)
}

func getPageCount(file io.ReadSeeker) (int, error) {
	conf := pdfmodel.NewDefaultConfiguration()
	count, err := api.PageCount(file, conf) // o similar según versión
	if err != nil {
		return 0, fmt.Errorf("error contando páginas: %w", err)
	}
	return count, err
}

func (s *BookService) getBookIdFromStoragePath(ctx context.Context, storagePath string) (string, error) {
	bookId, err := s.userBookRepo.GetBookIdFromStoragePath(ctx, storagePath)

	if err != nil {
		return "", err
	}

	return bookId, nil
}

func (s *BookService) DeleteBook(ctx context.Context, userBookId string) error {
	return s.userBookRepo.DeleteUserBook(ctx, userBookId)
}

func (s *BookService) GetBookById(ctx context.Context, userBookId string, userID string) (dto.UserBookSignUrlResponse, error) {
	userBook, err := s.userBookRepo.GetUserBookByBookId(ctx, userBookId, userID)

	if err != nil {
		return dto.UserBookSignUrlResponse{}, err
	}

	book, err := s.bookRepo.GetByBookId(ctx, userBook.BookId)
	if err != nil {
		return dto.UserBookSignUrlResponse{}, err
	}

	signUrl, err := s.storage.PresignGetURL(ctx, os.Getenv("S3_BUCKET"), book.StoragePath, 10*time.Minute)

	if err != nil {
		return dto.UserBookSignUrlResponse{}, err
	}

	bookSignUrl := dto.UserBookSignUrlResponse{
		ID:          userBookId,
		BookId:      userBookId,
		CurrentPage: userBook.CurrentPage,
		IsFavorite:  userBook.IsFavorite,
		LastOpened:  userBook.LastOpened,
		Title:       userBook.Title,
		Author:      userBook.Author,
		PageCount:   userBook.PageCount,
		ReadUrl:     signUrl,
	}

	return bookSignUrl, nil
}

func (s *BookService) ToggleFavorites(ctx context.Context, userId string, userBookId string) (bool, error) {
	return s.userBookRepo.ToggleFavorites(ctx, userId, userBookId)
}

func (s *BookService) UpdateProgress(ctx context.Context, userId string, userBookId string, currentPage int) error {
	if currentPage < 0 {
		return errors.New("current page cannot be negative")
	}

	return s.userBookRepo.UpdateProgressFromUserBook(ctx, userBookId, userId, currentPage)
}
