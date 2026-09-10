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
	userRepo     repository.UserRepository
}

func NewBookService(bookRepo repository.BookRepository, userBookRepo repository.UserBookRepository, storage storage.StorageClient, userRepo repository.UserRepository) *BookService {
	return &BookService{
		bookRepo:     bookRepo,
		userBookRepo: userBookRepo,
		storage:      storage,
		userRepo:     userRepo,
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
func (s *BookService) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, clerkUserID string, file io.ReadSeeker) error {

	bookHash, err := getBookHash(file)
	if err != nil {
		return fmt.Errorf("error calculando hash: %w", err)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("error reseteando archivo antes de contar páginas: %w", err)
	}

	pageCount, err := getPageCount(file)
	if err != nil {
		return fmt.Errorf("error contando páginas: %w", err)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("error reseteando archivo antes de subir: %w", err)
	}

	// Necesitamos el UUID interno del usuario, no el clerk_user_id,
	// porque user_books.user_id referencia a users.id.
	internalUserID, err := s.userRepo.GetIdByClerkId(ctx, clerkUserID)
	if err != nil {
		return fmt.Errorf("error resolviendo usuario: %w", err)
	}

	// Verificar que el libro no exista ya en el storage (dedupe por hash)
	existsBook, err := s.isBookInStorage(ctx, bookHash)
	if err != nil {
		return fmt.Errorf("error verificando existencia del libro: %w", err)
	}

	if existsBook {
		bookId, err := s.bookRepo.GetBookIdByHash(ctx, bookHash)
		if err != nil {
			return fmt.Errorf("error obteniendo libro existente: %w", err)
		}

		userBook := model.UserBook{
			UserId:     internalUserID.String(),
			BookId:     bookId,
			LastOpened: time.Now(),
		}

		if err := s.userBookRepo.SaveUserBook(ctx, userBook); err != nil {
			return fmt.Errorf("error vinculando libro existente al usuario: %w", err)
		}

		return nil // <- clave: cortar acá para no seguir de largo
	}

	storagePath := generateS3Key(clerkUserID, bookHash, bookRequest.Title)
	bookId := uuid.New().String()

	if err := s.storage.UploadFile(ctx, file, storagePath); err != nil {
		return fmt.Errorf("error subiendo archivo: %w", err)
	}

	if err := s.bookRepo.AddBook(ctx, bookRequest, bookId, bookHash, pageCount, storagePath); err != nil {
		return fmt.Errorf("error guardando libro: %w", err)
	}

	userBook := model.UserBook{
		UserId:     internalUserID.String(),
		BookId:     bookId,
		LastOpened: time.Now(),
	}

	if err := s.userBookRepo.SaveUserBook(ctx, userBook); err != nil {
		return fmt.Errorf("error vinculando libro al usuario: %w", err)
	}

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

func (s *BookService) DeleteBook(ctx context.Context, userBookId string, userId string) error {
	return s.userBookRepo.DeleteUserBook(ctx, userBookId, userId)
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
		BookId:      userBook.BookId,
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
