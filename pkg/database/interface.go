package database

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// ITx represents an active database transaction.
// The caller must call Commit or Rollback exactly once.
type ITx interface {
	sqlx.ExtContext
	Commit() error
	Rollback() error
}

// IDatabase is the main database access interface.
// Begin starts a transaction and injects it into the returned context.
// Repositories call GetDB(ctx) — they receive the active TX transparently.
type IDatabase interface {
	Begin(ctx context.Context) (ITx, context.Context, error)
	GetDB(ctx context.Context) sqlx.ExtContext
	GetRawDB() *sqlx.DB
	Close() error
}
