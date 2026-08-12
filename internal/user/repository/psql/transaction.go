package psql

import (
	"context"
	"database/sql"

	"simora/pkg/transaction"
)

var _ transaction.Manager = (*TxManager)(nil)

type TxManager struct {
	db *sql.DB
}

func NewTxManager(
	db *PsqlDB,
) *TxManager {

	return &TxManager{
		db: db.Conn(),
	}
}
func (m *TxManager) WithinTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) (err error) {

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {

		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}

		if err != nil {
			_ = tx.Rollback()
			return
		}

		err = tx.Commit()
	}()

	ctx = withTx(ctx, tx)

	err = fn(ctx)

	return
}
