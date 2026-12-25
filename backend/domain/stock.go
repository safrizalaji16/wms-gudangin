package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const (
	MutationInbound         = "inbound"
	MutationOutbound        = "outbound"
	MutationInboundCancel   = "inbound_cancel"
	MutationOutboundCancel  = "outbound_cancel"
	MutationStockAdjustment = "stock_adjustment"
	MutationStockOpname     = "stock_opname"
)

const (
	StockStatusEmpty = "EMPTY"
	StockStatusLow   = "LOW"
	StockStatusSafe  = "SAFE"
)

type Stock struct {
	ProductID   string `db:"product_id"`
	WarehouseID string `db:"warehouse_id"`
	TotalPcs    int    `db:"total_pcs"`
}

type StockMutation struct {
	MutationPK      string       `db:"mutation_pk"`
	MutationSource  string       `db:"mutation_source"`
	ReferenceID     string       `db:"reference_id"`
	ReferenceNo     string       `db:"reference_no"`
	WarehouseID     string       `db:"warehouse_id"`
	ProductID       string       `db:"product_id"`
	QtyPcs          int          `db:"qty_pcs"`
	BalanceAfterPcs int          `db:"balance_after_pcs"`
	CreatedAt       sql.NullTime `db:"created_at"`
}

type StockRepository interface {
	TransactionManager
	// GetBalanceForUpdate locks the balance row until the transaction ends.
	GetBalanceForUpdate(ctx context.Context, tx Transaction, productID string, warehouseID string) (int, error)
	UpsertBalance(ctx context.Context, tx Transaction, stock Stock) error
	CreateMutation(ctx context.Context, tx Transaction, mutation StockMutation) error
	GetStock(ctx context.Context, filter dto.StockFilter) ([]dto.StockData, int, error)
	GetMutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, int, error)
}

type StockService interface {
	Index(ctx context.Context, filter dto.StockFilter) ([]dto.StockData, dto.PaginationMeta, error)
	Mutations(ctx context.Context, filter dto.StockMutationFilter) (dto.PaginatedResponse[dto.StockMutationData], error)
}
