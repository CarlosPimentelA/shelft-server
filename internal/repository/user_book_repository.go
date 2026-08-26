package repository

import (
	"context"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserBookRepository interface {
	GetAllBooksFromUser(ctx context.Context) ([]model.Book, error)
	GetByUserBookId(ctx context.Context, bookId string) (model.Book, error)
	AddUserBook(ctx context.Context, bookRequest dto.CreateBookRequest) error
	DeleteUserBook(ctx context.Context, bookId string) error
	UpdateProgressFromUserBook(ctx context.Context, bookId string) error
	ChangeToFavoriteUserBook(ctx context.Context, bookId string) error
}

type UserBookRepositorySQL struct {
	db *pgxpool.Pool
}

// AddUserBook implements [UserBookRepository].
func (u *UserBookRepositorySQL) AddUserBook(ctx context.Context, bookRequest dto.CreateBookRequest) error {
	panic("unimplemented")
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
