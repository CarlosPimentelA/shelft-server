package repository

import (
	"context"
	"fmt"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserBookRepository interface {
	GetAllBooksFromUser(ctx context.Context, userId string) ([]model.UserBook, error)
	GetByUserBookId(ctx context.Context, userBookId string) (model.UserBook, error)
	SaveUserBook(ctx context.Context, userBook model.UserBook) error
	DeleteUserBook(ctx context.Context, userBookId string) error
	UpdateProgressFromUserBook(ctx context.Context, userBookId string, userId string, currentPage int) error
	GetBookIdFromStoragePath(ctx context.Context, storagePath string) (string, error)
	GetUserBookByBookId(ctx context.Context, userBookId string, userID string) (dto.UserBookResponse, error)
	ToggleFavorites(ctx context.Context, userId string, userBookId string) (bool, error)
}

type UserBookRepositorySQL struct {
	db *pgxpool.Pool
}

// ToggleFavorites implements [UserBookRepository].
func (u *UserBookRepositorySQL) ToggleFavorites(ctx context.Context, userId string, userBookId string) (bool, error) {
	query := `
	UPDATE user_books
	SET is_favorite = NOT is_favorite
	WHERE id = $1 AND user_id = $2
	RETURNING is_favorite
	`

	var isFavorite bool
	err := u.db.QueryRow(ctx, query, userBookId, userId).Scan(&isFavorite)
	if err != nil {
		return false, err
	}

	return isFavorite, nil
}

func (u *UserBookRepositorySQL) GetUserBookByBookId(ctx context.Context, userBookId string, userID string) (dto.UserBookResponse, error) {
	query := `
	SELECT ub.id, ub.book_id, ub.current_page, ub.is_favorite, ub.last_opened,
	       b.title, b.author, b.page_count
	FROM user_books ub
	JOIN books b ON b.id = ub.book_id
	WHERE ub.id = $1 AND ub.user_id = $2
	`

	rows, err := u.db.Query(ctx, query, userBookId, userID)
	if err != nil {
		return dto.UserBookResponse{}, err
	}

	userBook, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[dto.UserBookResponse])
	if err != nil {
		return dto.UserBookResponse{}, err
	}

	return userBook, nil
}

// SaveUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) SaveUserBook(ctx context.Context, userBook model.UserBook) error {
	query := `
	INSERT INTO user_books (user_id, book_id, current_page, last_opened, is_favorite, created_at) 
	VALUES ($1, $2, $3, $4, $5, $6);
	`

	_, err := u.db.Exec(ctx, query,
		userBook.UserId,
		userBook.BookId,
		userBook.CurrentPage,
		userBook.LastOpened,
		userBook.IsFavorite,
		userBook.CreatedAt)

	if err != nil {
		return err
	}
	return nil
}

// DeleteUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) DeleteUserBook(ctx context.Context, userBookId string) error {
	query := `
	DELETE FROM books WHERE book_id = $1
	`

	_, err := u.db.Exec(ctx, query, userBookId)
	if err != nil {
		return err
	}

	return nil
}

// GetAllBooksFromUser implements [UserBookRepository].
func (u *UserBookRepositorySQL) GetAllBooksFromUser(ctx context.Context, userId string) ([]model.UserBook, error) {
	query := `
	SELECT * FROM books WHERE user_id = $1;
	`

	rows, err := u.db.Query(ctx, query, userId)
	if err != nil {
		return nil, err
	}

	books, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.UserBook])
	if err != nil {
		return nil, fmt.Errorf("error collecting book rows: %w", err)
	}

	return books, nil
}

// GetByUserBookId implements [UserBookRepository].
func (u *UserBookRepositorySQL) GetByUserBookId(ctx context.Context, userBookId string) (model.UserBook, error) {
	query := `
	SELECT *
	FROM user_books 
	WHERE id = $1
	`
	var userBook model.UserBook
	err := u.db.QueryRow(ctx, query, userBookId).Scan(&userBook)
	if err != nil {
		return model.UserBook{}, err
	}

	return userBook, nil
}

// UpdateProgressFromUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) UpdateProgressFromUserBook(ctx context.Context, userBookId string, userId string, currentPage int) error {
	query := `
	UPDATE user_books SET current_page = $1, last_opened = now() WHERE id = $2 AND user_id = $3
	`

	tag, err := u.db.Exec(ctx, query, currentPage, userBookId, userId)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (u *UserBookRepositorySQL) GetBookIdFromStoragePath(ctx context.Context, storagePath string) (string, error) {
	query := `
	SELECT book_id 
	FROM user_books 
	WHERE storage_path = $1
	`
	var bookId string
	err := u.db.QueryRow(ctx, query, storagePath).Scan(&bookId)
	if err != nil {
		return "", err
	}

	return bookId, nil
}

func NewUserBookRepository(db *pgxpool.Pool) UserBookRepository {
	return &UserBookRepositorySQL{
		db: db,
	}
}
