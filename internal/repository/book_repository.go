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
	AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, id string, hash string, pageCount int, storagePath string) error
	DeleteBook(ctx context.Context, storagePath string) error
	UpdateProgressFromBook(ctx context.Context, bookId string) error
	ChangeToFavoriteBook(ctx context.Context, bookId string) error
	GetBookIdByHash(ctx context.Context, hash string) (string, error)
	ExistsByHash(ctx context.Context, hash string) (bool, error)
}

type BookRepositorySQL struct {
	db *pgxpool.Pool
}

// AddBook implements [BookRepository].
func (b *BookRepositorySQL) AddBook(ctx context.Context, bookRequest dto.CreateBookRequest, id string, hash string, pageCount int, storagePath string) error {
	query := `
	INSERT INTO books (id, title, hash, author, page_count, storage_path) 
	VALUES ($1, $2, $3, $4, $5, $6);
	`

	_, err := b.db.Exec(ctx, query, id, bookRequest.Title, hash, bookRequest.Author, pageCount, storagePath)

	if err != nil {
		return err
	}

	return nil
}

// ChangeToFavoriteBook implements [BookRepository].
func (b *BookRepositorySQL) ChangeToFavoriteBook(ctx context.Context, bookId string) error {
	panic("unimplemented")
}

// DeleteBook implements [BookRepository].
func (b *BookRepositorySQL) DeleteBook(ctx context.Context, storagePath string) error {
	query := `
	DELETE FROM books WHERE storage_path = $1
	`

	_, err := b.db.Exec(ctx, query, storagePath)

	if err != nil {
		return err
	}

	return nil
}

// GetAll implements [BookRepository].
func (b *BookRepositorySQL) GetAll(ctx context.Context) ([]model.Book, error) {
	query := `
	SELECT * FROM books;
	`

	rows, err := b.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	books, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Book])
	if err != nil {
		return nil, fmt.Errorf("error collecting book rows: %w", err)
	}

	return books, nil
}

// GetByBookId implements [BookRepository].
func (b *BookRepositorySQL) GetByBookId(ctx context.Context, bookId string) (model.Book, error) {
	query := `
	SELECT id, title, hash, author, page_count, storage_path, created_at
	FROM books
	WHERE id = $1;
	`

	rows, err := b.db.Query(ctx, query, bookId)
	if err != nil {
		return model.Book{}, err
	}

	book, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[model.Book])
	if err != nil {
		return model.Book{}, fmt.Errorf("error collecting book row: %w", err)
	}

	return book, nil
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
