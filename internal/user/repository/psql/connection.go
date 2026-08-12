package psql

import (
	"context"
	"database/sql"
)

type DBTX interface {
	ExecContext(
		context.Context,
		string,
		...any,
	) (sql.Result, error)

	QueryContext(
		context.Context,
		string,
		...any,
	) (*sql.Rows, error)

	QueryRowContext(
		context.Context,
		string,
		...any,
	) *sql.Row
}

func (db *PsqlDB) Connection(ctx context.Context) DBTX {
	if tx, ok := txFromContext(ctx); ok {
		return tx
	}

	return db.db
}
