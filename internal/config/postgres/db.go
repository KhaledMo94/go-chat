package postgres

import (
	"context"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/KhaledMo94/go-chat/internal/config"
)

// DB is the GORM connection. Methods added here sit alongside the promoted
// gorm.DB methods.
type DB struct {
	*gorm.DB
}

var _ config.Pinger = (*DB)(nil)

// New opens GORM with cfg and checks that Postgres accepts connections.
func New(ctx context.Context, cfg Config) (*DB, error) {
	gormDB, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("postgres pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxConns)
	sqlDB.SetMaxIdleConns(cfg.MinConns)

	db := &DB{DB: gormDB}
	if err := db.Health(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Ping reports whether Postgres is accepting connections.
func (db *DB) Ping(ctx context.Context) config.Status {
	if err := db.Health(ctx); err != nil {
		return config.Status{Err: err}
	}
	return config.Status{Healthy: true}
}

// Health reports whether Postgres accepts a connection from the pool.
func (db *DB) Health(ctx context.Context) error {
	if db == nil || db.DB == nil {
		return fmt.Errorf("postgres is not open")
	}
	sqlDB, err := db.DB.DB()
	if err != nil {
		return fmt.Errorf("postgres health: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres health: %w", err)
	}
	return nil
}

// Close closes every connection in the pool.
func (db *DB) Close() {
	if db == nil || db.DB == nil {
		return
	}
	sqlDB, err := db.DB.DB()
	if err != nil {
		return
	}
	_ = sqlDB.Close()
}
