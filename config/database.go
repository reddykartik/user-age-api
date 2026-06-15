package config

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

func ConnectDB(cfg Config) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(
		context.Background(),
		cfg.DatabaseURL,
	)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	err = db.Ping(ctx)
	if err != nil {
		// clean up partially initialized pool
		db.Close()
		return nil, err
	}

	return db, nil
}
