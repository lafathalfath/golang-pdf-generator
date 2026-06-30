package database

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoreTx_ExtractTx(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	mock.ExpectBegin()

	tx, err := sqlxDB.BeginTxx(context.Background(), nil)
	require.NoError(t, err)
	mock.ExpectRollback()

	ctx := storeTx(context.Background(), tx)
	extracted := extractTx(ctx)

	require.NotNil(t, extracted)
	assert.Equal(t, tx, extracted)

	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestExtractTx_ReturnsNilWhenNoTx(t *testing.T) {
	tx := extractTx(context.Background())
	assert.Nil(t, tx)
}

func TestHasTx(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	mock.ExpectBegin()
	tx, err := sqlxDB.BeginTxx(context.Background(), nil)
	require.NoError(t, err)
	mock.ExpectRollback()

	assert.False(t, HasTx(context.Background()))
	assert.True(t, HasTx(storeTx(context.Background(), tx)))

	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}
