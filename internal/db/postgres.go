package db

import (
	"database/sql"
	"log/slog"

	_ "github.com/lib/pq"

	"github.com/better-timur/userSubscriptions/internal/config"
)

func NewPostgres(cfg config.DBConfig) (*sql.DB, error) {
	slog.Info("opening postgres connection")
	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	slog.Info("postgres connection established")

	return db, nil
}
