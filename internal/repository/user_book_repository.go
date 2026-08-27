package repository

import (
	"context"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserBookRepository interface {
	GetAllBooksFromUser(ctx context.Context) ([]model.Book, error)
	GetByUserBookId(ctx context.Context, bookId string) (model.Book, error)
	SaveUserBook(ctx context.Context, userBook model.UserBook) error
	DeleteUserBook(ctx context.Context, bookId string) error
	UpdateProgressFromUserBook(ctx context.Context, bookId string) error
	ChangeToFavoriteUserBook(ctx context.Context, bookId string) error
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
func (u *UserBookRepositorySQL) DeleteUserBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

// GetAllBooksFromUser implements [UserBookRepository].
func (u *UserBookRepositorySQL) GetAllBooksFromUser(ctx context.Context) ([]model.Book, error) {
	panic("unimplemented")
}

// GetByUserBookId implements [UserBookRepository].
func (u *UserBookRepositorySQL) GetByUserBookId(ctx context.Context, bookId string) (model.Book, error) {
	panic("unimplemented")
}

// UpdateProgressFromUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) UpdateProgressFromUserBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

func NewUserBookRepository(db *pgxpool.Pool) UserBookRepository {
	return &UserBookRepositorySQL{
		db: db,
	}
}
