package db

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect(connectString string) (*sqlx.DB, error) {
	const dbDriver = "postgres"
	db, err := sqlx.Open(dbDriver, connectString)
	if err != nil {
		return nil, fmt.Errorf("failed at connect database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Failed at ping to db: %w", err)
	}

	slog.Debug("database connection established",
		slog.Int("max_open_conns", 25),
		slog.Int("max_idle_conns", 5),
	)
	return db, nil
}
