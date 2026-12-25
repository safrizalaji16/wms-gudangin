package service

import (
	"backend/domain"
	"backend/internal/util"
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// stockDocument is the business document that causes a stock change.
type stockDocument struct {
	Source      string
	ID          string
	Number      string
	WarehouseID string
	At          time.Time
}

type stockChange struct {
	ProductID    string
	ProductLabel string
	DeltaPcs     int
}

// applyStockChanges is the only place that writes stock balances. For every
// change it locks the balance, rejects a negative result and records the
// mutation. It returns the new balance per change, in the order given.
func applyStockChanges(ctx context.Context, tx domain.Transaction, stockRepo domain.StockRepository, document stockDocument, changes []stockChange) ([]int, error) {
	balances := make([]int, len(changes))
	for _, index := range lockOrder(changes) {
		change := changes[index]
		current, err := stockRepo.GetBalanceForUpdate(ctx, tx, change.ProductID, document.WarehouseID)
		if err != nil {
			return nil, err
		}
		balance := current + change.DeltaPcs
		if balance < 0 {
			return nil, util.Conflict("Stok %s tidak cukup: tersedia %d pcs, dibutuhkan %d pcs", change.ProductLabel, current, -change.DeltaPcs)
		}
		if err := stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   change.ProductID,
			WarehouseID: document.WarehouseID,
			TotalPcs:    balance,
		}); err != nil {
			return nil, err
		}
		if err := stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  document.Source,
			ReferenceID:     document.ID,
			ReferenceNo:     document.Number,
			WarehouseID:     document.WarehouseID,
			ProductID:       change.ProductID,
			QtyPcs:          change.DeltaPcs,
			BalanceAfterPcs: balance,
			CreatedAt:       sql.NullTime{Valid: true, Time: document.At},
		}); err != nil {
			return nil, err
		}
		balances[index] = balance
	}
	return balances, nil
}

// lockOrder sorts changes by product so that concurrent transactions lock
// balances in the same order and cannot deadlock each other.
func lockOrder(changes []stockChange) []int {
	order := make([]int, len(changes))
	for index := range changes {
		order[index] = index
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return strings.Compare(changes[a].ProductID, changes[b].ProductID)
	})
	return order
}
