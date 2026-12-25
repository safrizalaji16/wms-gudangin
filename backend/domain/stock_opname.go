package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const OpnameStatusReconciled = "RECONCILED"

type StockOpname struct {
	OpnamePK       string         `db:"opname_pk"`
	OpnameNo       string         `db:"opname_no"`
	WarehouseID    string         `db:"warehouse_id"`
	WarehouseName  string         `db:"warehouse_name"`
	Status         string         `db:"status"`
	Note           string         `db:"note"`
	CreatedBy      sql.NullString `db:"created_by"`
	CreatedByName  sql.NullString `db:"created_by_name"`
	CreatedByEmail sql.NullString `db:"created_by_email"`
	CreatedAt      sql.NullTime   `db:"created_at"`
	UpdatedAt      sql.NullTime   `db:"updated_at"`
}

type StockOpnameItem struct {
	OpnameItemPK  string         `db:"opname_item_pk"`
	OpnameID      string         `db:"opname_id"`
	ProductID     string         `db:"product_id"`
	ProductSKU    string         `db:"product_sku"`
	ProductName   string         `db:"product_name"`
	SystemPcs     int            `db:"system_pcs"`
	CountedPcs    int            `db:"counted_pcs"`
	DifferencePcs int            `db:"difference_pcs"`
	AdjustmentID  sql.NullString `db:"adjustment_id"`
	CreatedAt     sql.NullTime   `db:"created_at"`
}

type StockOpnameRepository interface {
	CreateHeader(ctx context.Context, tx Transaction, opname StockOpname) error
	CreateItem(ctx context.Context, tx Transaction, item StockOpnameItem) error
	GetAll(ctx context.Context, filter dto.HistoryFilter) ([]StockOpname, int, error)
	GetByID(ctx context.Context, id string) (StockOpname, error)
	GetItemsByOpnameID(ctx context.Context, opnameID string) ([]StockOpnameItem, error)
}

type StockOpnameService interface {
	Create(ctx context.Context, auth AuthUser, req dto.CreateStockOpnameRequest) (dto.StockOpnameData, error)
	Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockOpnameData], error)
	Show(ctx context.Context, id string) (dto.StockOpnameData, error)
}
