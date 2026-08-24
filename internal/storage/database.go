package storage

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDbPool(ctx context.Context) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(os.Getenv("DB_URL"))
	if err != nil {
		return nil, fmt.Errorf("parseando configuración: %w", err)
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctxTimeout, config)
	if err != nil {
		return nil, fmt.Errorf("creando pool: %w", err)
	}

	if err := pool.Ping(ctxTimeout); err != nil {
		pool.Close() // aquí sí cerramos, porque falló y no lo vamos a usar
		return nil, fmt.Errorf("ping fallido: %w", err)
	}

	fmt.Println("¡Conectado exitosamente al Transaction Pooler de Supabase!")
	return pool, nil
}
