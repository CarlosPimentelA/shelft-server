package repository

import (
	"context"
	"errors"
	"fmt"
	"pdf-reader/internal/dto"
	"pdf-reader/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookRepository interface {
	GetAll(ctx context.Context) ([]model.Book, error)
	GetByBookId(ctx context.Context, bookId string) (model.Book, error)
	AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, id string, hash string, page_count int, storage_path string)
	DeleteBook(ctx context.Context, bookId string) error
	UpdateProgressFromBook(ctx context.Context, bookId string) error
	ChangeToFavoriteBook(ctx context.Context, bookId string) error
	GetBookIdByHash(ctx context.Context, hash string) (string, error)
	ExistsByHash(ctx context.Context, hash string) (bool, error)
}

type BookRepositorySQL struct {
	db *pgxpool.Pool
}

// AddBook implements [BookRepository].
func (b *BookRepositorySQL) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, id string, hash string, page_count int, storage_path string) {
	query := `
	INSERT INTO books (id, title, hash, author, page_count, storage_path) 
	VALUES ($1, $2, $3, $4, $5, $6);
	`

	b.db.QueryRow(ctx, query, id, bookRequest.Title, hash, bookRequest.Author, page_count, storage_path)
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

func (b *BookRepositorySQL) GetBookIdByHash(ctx context.Context, hash string) (string, error) {
	query := `SELECT books.id FROM books WHERE hash = $1;`

	var bookId string
	err := b.db.QueryRow(ctx, query, hash).Scan(&bookId)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fmt.Print("No se encontraron libros con ese hash")
		}

		return "", err
	}

	return bookId, nil
}

func (b *BookRepositorySQL) ExistsByHash(ctx context.Context, hash string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM books WHERE hash = $1);`

	var exists bool
	err := b.db.QueryRow(ctx, query, hash).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func NewBookRepository(db *pgxpool.Pool) BookRepository {
	return &BookRepositorySQL{
		db: db,
	}
}
