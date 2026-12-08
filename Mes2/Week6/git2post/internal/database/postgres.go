package database

import (
	"context"
	"errors"
	"os"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool (ctx context.Context) (*pgxpool.Pool, error){

	databaseUrl := os.Getenv("DATABASE_URL")

	if databaseUrl == "" {
		return nil, errors.New("DATABASE_URL is not configured")
	}

	config, err := pgxpool.ParseConfig(databaseUrl)

	if err != nil {
		return nil, err
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}