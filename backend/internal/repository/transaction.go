package repository

import (
	"backend/domain"
	"database/sql"
	"errors"
)

func sqlTransaction(tx domain.Transaction) (*sql.Tx, error) {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return nil, errors.New("invalid database transaction")
	}
	return sqlTx, nil
}
