package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const (
	MutationInbound        = "inbound"
	MutationOutbound       = "outbound"
	MutationInboundCancel  = "inbound_cancel"
	MutationOutboundCancel = "outbound_cancel"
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
	BeginTx(ctx context.Context) (Transaction, error)
	GetBalanceForUpdate(ctx context.Context, tx Transaction, productID string, warehouseID string) (int, error)
	GetBalance(ctx context.Context, productID string, warehouseID string) (int, error)
	UpsertBalance(ctx context.Context, tx Transaction, stock Stock) error
	CreateMutation(ctx context.Context, tx Transaction, mutation StockMutation) error
	GetGlobalStock(ctx context.Context) ([]dto.StockData, error)
	GetStockByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
	GetStockByProduct(ctx context.Context, productID string) ([]dto.StockData, error)
	GetMutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, int, error)
}

type StockService interface {
	Global(ctx context.Context) ([]dto.StockData, error)
	ByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
	ByProduct(ctx context.Context, productID string) ([]dto.StockData, error)
	Mutations(ctx context.Context, filter dto.StockMutationFilter) (dto.PaginatedResponse[dto.StockMutationData], error)
}
