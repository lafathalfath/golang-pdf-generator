package database

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDatabase(t *testing.T) (*Database, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return newDatabase(sqlx.NewDb(db, "sqlmock")), mock
}

func TestNewDatabase(t *testing.T) {
	d, _ := newTestDatabase(t)
	assert.NotNil(t, d)
}

func TestGetDB_ReturnsDBOutsideTx(t *testing.T) {
	d, _ := newTestDatabase(t)
	exec := d.GetDB(context.Background())
	_, isDB := exec.(*sqlx.DB)
	assert.True(t, isDB, "expected *sqlx.DB outside transaction")
}

func TestBegin_CommitsOnSuccess(t *testing.T) {
	d, mock := newTestDatabase(t)

	mock.ExpectBegin()
	mock.ExpectCommit()

	tx, txCtx, err := d.Begin(context.Background())
	require.NoError(t, err)

	exec := d.GetDB(txCtx)
	_, isTx := exec.(*sqlx.Tx)
	assert.True(t, isTx, "expected *sqlx.Tx inside txCtx")

	require.NoError(t, tx.Commit())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBegin_RollbackSucceeds(t *testing.T) {
	d, mock := newTestDatabase(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	tx, _, err := d.Begin(context.Background())
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetDB_ReturnsTxInsideTxCtx(t *testing.T) {
	d, mock := newTestDatabase(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	tx, txCtx, err := d.Begin(context.Background())
	require.NoError(t, err)

	exec := d.GetDB(txCtx)
	_, isTx := exec.(*sqlx.Tx)
	assert.True(t, isTx, "expected *sqlx.Tx when txCtx is used")

	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}
