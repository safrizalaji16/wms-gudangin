package domain

import "context"

type Transaction interface {
	Commit() error
	Rollback() error
}

type TransactionManager interface {
	BeginTx(ctx context.Context) (Transaction, error)
}
