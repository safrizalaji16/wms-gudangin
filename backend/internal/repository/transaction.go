package repository

import (
	"backend/domain"
	"context"
	"database/sql"
	"errors"

	"github.com/doug-martin/goqu/v9"
)

const goquDialect = "default"

type transactionManager struct {
	con *sql.DB
}

func NewTransactionManager(con *sql.DB) domain.TransactionManager {
	return &transactionManager{con: con}
}

func (m transactionManager) BeginTx(ctx context.Context) (domain.Transaction, error) {
	return m.con.BeginTx(ctx, nil)
}

func sqlTransaction(tx domain.Transaction) (*sql.Tx, error) {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return nil, errors.New("invalid database transaction")
	}
	return sqlTx, nil
}

func goquTransaction(tx domain.Transaction) (*goqu.TxDatabase, error) {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return nil, err
	}
	return goqu.NewTx(goquDialect, sqlTx), nil
}

func execInTransaction(ctx context.Context, tx domain.Transaction, query string, args ...any) (sql.Result, error) {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return nil, err
	}
	result, err := sqlTx.ExecContext(ctx, query, args...)
	return result, translateError(err)
}
