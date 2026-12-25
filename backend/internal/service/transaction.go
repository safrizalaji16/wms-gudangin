package service

import (
	"backend/domain"
	"context"
)

// inTransaction runs work in one database transaction. If work or the commit
// fails, nothing it wrote is kept.
func inTransaction(ctx context.Context, manager domain.TransactionManager, work func(tx domain.Transaction) error) error {
	tx, err := manager.BeginTx(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err := work(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}
