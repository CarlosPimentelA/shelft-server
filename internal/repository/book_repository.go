package repository

import (
	"context"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BookRepository interface {
	GetAll(ctx context.Context) ([]model.Book, error)
	GetByBookId(ctx context.Context, bookId string) (model.Book, error)
	AddBook(ctx context.Context, bookRequest dto.CreateBookRequest) error
	DeleteBook(ctx context.Context, bookId string) error
	UpdateProgressFromBook(ctx context.Context, bookId string) error
	ChangeToFavoriteBook(ctx context.Context, bookId string) error
}

type BookRepositorySQL struct {
	db *pgxpool.Pool
}

// AddBook implements [BookRepository].
func (b *BookRepositorySQL) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest) error {
	panic("unimplemented")
}

// ChangeToFavoriteBook implements [BookRepository].
func (b *BookRepositorySQL) ChangeToFavoriteBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

// DeleteBook implements [BookRepository].
func (b *BookRepositorySQL) DeleteBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

// GetAll implements [BookRepository].
func (b *BookRepositorySQL) GetAll(ctx context.Context) ([]model.Book, error) {
	query := `
	SELECT * FROM books;
	`

	_, err := b.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	return []model.Book{}, nil
}

// GetByBookId implements [BookRepository].
func (b *BookRepositorySQL) GetByBookId(ctx context.Context, bookId string) (model.Book, error) {
	panic("unimplemented")
}

// UpdateProgressFromBook implements [BookRepository].
func (b *BookRepositorySQL) UpdateProgressFromBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

func NewBookRepository(db *pgxpool.Pool) BookRepository {
	return &BookRepositorySQL{
		db: db,
	}
}
