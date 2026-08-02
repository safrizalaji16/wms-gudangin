package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const MutationStockAdjustment = "stock_adjustment"

type StockAdjustment struct {
	AdjustmentPK   string         `db:"adjustment_pk"`
	AdjustmentNo   string         `db:"adjustment_no"`
	WarehouseID    string         `db:"warehouse_id"`
	WarehouseName  string         `db:"warehouse_name"`
	Note           string         `db:"note"`
	CreatedBy      sql.NullString `db:"created_by"`
	CreatedByName  sql.NullString `db:"created_by_name"`
	CreatedByEmail sql.NullString `db:"created_by_email"`
	CreatedAt      sql.NullTime   `db:"created_at"`
	UpdatedAt      sql.NullTime   `db:"updated_at"`
}

type StockAdjustmentItem struct {
	AdjustmentItemPK string       `db:"adjustment_item_pk"`
	AdjustmentID     string       `db:"adjustment_id"`
	ProductID        string       `db:"product_id"`
	ProductSKU       string       `db:"product_sku"`
	ProductName      string       `db:"product_name"`
	QtyPcs           int          `db:"qty_pcs"`
	BalanceAfterPcs  int          `db:"balance_after_pcs"`
	CreatedAt        sql.NullTime `db:"created_at"`
}

type StockAdjustmentRepository interface {
	CreateHeader(ctx context.Context, tx Transaction, adjustment StockAdjustment) error
	CreateItem(ctx context.Context, tx Transaction, item StockAdjustmentItem) error
	GetAll(ctx context.Context, filter dto.HistoryFilter) ([]StockAdjustment, int, error)
	GetByID(ctx context.Context, id string) (StockAdjustment, error)
	GetItemsByAdjustmentID(ctx context.Context, adjustmentID string) ([]StockAdjustmentItem, error)
}

type StockAdjustmentService interface {
	Create(ctx context.Context, auth AuthUser, req dto.CreateStockAdjustmentRequest) (dto.StockAdjustmentData, error)
	Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockAdjustmentData], error)
	Show(ctx context.Context, id string) (dto.StockAdjustmentData, error)
}
