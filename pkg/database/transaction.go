package database

import (
	"context"
)

type txKey struct{}

func storeTx(ctx context.Context, tx ITx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

func extractTx(ctx context.Context) ITx {
	tx, ok := ctx.Value(txKey{}).(ITx)
	if !ok {
		return nil
	}
	return tx
}

// HasTx reports whether ctx carries an active transaction.
func HasTx(ctx context.Context) bool {
	return extractTx(ctx) != nil
}
