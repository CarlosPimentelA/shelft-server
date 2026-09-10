package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// GetOrCreate busca al usuario por clerk_user_id; si no existe, lo crea.
// Devuelve el UUID interno.
func (r *UserRepository) GetOrCreate(ctx context.Context, clerkUserID, displayName string) (uuid.UUID, error) {
	query := `
	INSERT INTO users (clerk_user_id, display_name)
	VALUES ($1, $2)
	ON CONFLICT (clerk_user_id) DO UPDATE SET clerk_user_id = EXCLUDED.clerk_user_id
	RETURNING id;
	`
	// El DO UPDATE "no-op" (reescribe la misma columna) es un truco para que
	// el RETURNING funcione también cuando la fila ya existía; con
	// DO NOTHING puro, la sentencia no devuelve fila en ese caso.

	var id uuid.UUID
	err := r.db.QueryRow(ctx, query, clerkUserID, displayName).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (r *UserRepository) GetIdByClerkId(ctx context.Context, clerkUserID string) (uuid.UUID, error) {
	query := `SELECT id FROM users WHERE clerk_user_id = $1;`

	var id uuid.UUID
	err := r.db.QueryRow(ctx, query, clerkUserID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("usuario no encontrado: clerk_user_id=%s", clerkUserID)
		}
		return uuid.Nil, fmt.Errorf("error consultando usuario: %w", err)
	}

	return id, nil
}
