package database

import (
	"context"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type Database struct {
	db *sqlx.DB
}

func newDatabase(db *sqlx.DB) *Database {
	return &Database{db: db}
}

func (d *Database) Close() error {
	return d.db.Close()
}

func (d *Database) GetRawDB() *sqlx.DB {
	return d.db
}

// Begin starts a transaction, injects it into a new context, and returns both.
// The caller must call tx.Rollback() (via defer) and tx.Commit() on success.
func (d *Database) Begin(ctx context.Context) (ITx, context.Context, error) {
	tx, err := d.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, ctx, err
	}
	return tx, storeTx(ctx, tx), nil
}

// GetDB returns the active transaction if one is present in ctx,
// otherwise returns the base *sqlx.DB. Repositories always call this.
func (d *Database) GetDB(ctx context.Context) sqlx.ExtContext {
	if tx := extractTx(ctx); tx != nil {
		return tx
	}
	return d.db
}

func Connect(ctx context.Context, cfg DBConfig) (*Database, error) {
	db, err := sqlx.ConnectContext(ctx, "pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("database: connect: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.MaxLifetimeMinutes) * time.Minute)

	return newDatabase(db), nil
}

// NewForTest creates a Database from an existing *sqlx.DB (e.g. sqlmock) for use in tests.
func NewForTest(db *sqlx.DB) *Database {
	return newDatabase(db)
}
