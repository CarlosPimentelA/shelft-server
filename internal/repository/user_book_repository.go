package repository

import (
	"context"
	"fmt"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserBookRepository interface {
	GetAllBooksFromUser(ctx context.Context, userId string) ([]model.Book, error)
	GetByUserBookId(ctx context.Context, bookId string) (model.Book, error)
	SaveUserBook(ctx context.Context, userBook model.UserBook) error
	DeleteUserBook(ctx context.Context, userBookId string) error
	UpdateProgressFromUserBook(ctx context.Context, userBookId string) error
	ChangeToFavoriteUserBook(ctx context.Context, userBookId string) error
	GetBookIdFromStoragePath(ctx context.Context, storagePath string) (string, error)
}

type UserBookRepositorySQL struct {
	db *pgxpool.Pool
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

// ChangeToFavoriteUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) ChangeToFavoriteUserBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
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
func (u *UserBookRepositorySQL) GetAllBooksFromUser(ctx context.Context, userId string) ([]model.Book, error) {
	query := `
	SELECT * FROM books WHERE user_id = $1;
	`

	rows, err := u.db.Query(ctx, query, userId)
	if err != nil {
		return nil, err
	}

	books, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Book])
	if err != nil {
		return nil, fmt.Errorf("error collecting book rows: %w", err)
	}

	return books, nil
}

// GetByUserBookId implements [UserBookRepository].
func (u *UserBookRepositorySQL) GetByUserBookId(ctx context.Context, bookId string) (model.Book, error) {
	panic("unimplemented")
}

// UpdateProgressFromUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) UpdateProgressFromUserBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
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
