package storage

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDbPool(ctx context.Context) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(os.Getenv("DB_URL"))
	if err != nil {
		return nil, fmt.Errorf("parseando configuración: %w", err)
	}

	// Necesario porque nos conectamos al Transaction Pooler de Supabase
	// (puerto 6543): en ese modo, cada query puede caer en una conexión
	// física distinta del pool, y el caché de prepared statements de pgx
	// choca con statements ya preparados por otra sesión. SimpleProtocol
	// manda cada query como texto plano en vez de prepararlo, evitando el
	// problema.
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	// Crear el pool con el contexto general de la app
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("creando pool: %w", err)
	}

	// Timeout únicamente para la verificación inicial (Ping)
	pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping fallido: %w", err)
	}

	fmt.Println("¡Conectado exitosamente al Transaction Pooler de Supabase!")
	return pool, nil
}
