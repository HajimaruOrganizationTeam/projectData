package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"example.com/r2-upload-backend/shared/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(cfg config.DatabaseConfig) (*sql.DB, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxIdleConns(1)
	db.SetMaxOpenConns(3)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := Ping(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

type Pinger struct {
	DB *sql.DB
}

func (p Pinger) Ping(ctx context.Context) error {
	if p.DB == nil {
		return fmt.Errorf("postgres ping: database is not connected")
	}
	return Ping(ctx, p.DB)
}

func Ping(ctx context.Context, db *sql.DB) error {
	var result int
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&result); err != nil {
		return fmt.Errorf("postgres ping: %w", err)
	}
	if result != 1 {
		return fmt.Errorf("postgres ping: unexpected result %d", result)
	}
	return nil
}
