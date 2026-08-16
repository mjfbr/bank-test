package repository

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool cria o pool de conexões e executa a migração inicial (idempotente).
func NewPool(ctx context.Context, dbURL, migrationPath string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	sql, err := os.ReadFile(migrationPath)
	if err != nil {
		return nil, fmt.Errorf("ler migração: %w", err)
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		return nil, fmt.Errorf("aplicar migração: %w", err)
	}
	return pool, nil
}
