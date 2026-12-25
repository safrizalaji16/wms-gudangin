package dto

type StockData struct {
	ProductID     string    `db:"product_id" json:"productId"`
	ProductSKU    string    `db:"product_sku" json:"productSku"`
	ProductName   string    `db:"product_name" json:"productName"`
	WarehouseID   string    `db:"warehouse_id" json:"warehouseId"`
	WarehouseName string    `db:"warehouse_name" json:"warehouseName"`
	QtyDus        int       `db:"qty_dus" json:"qtyDus"`
	QtyPcs        int       `db:"qty_pcs" json:"qtyPcs"`
	TotalPcs      int       `db:"total_pcs" json:"totalPcs"`
	MinStockPcs   int       `db:"min_stock_pcs" json:"minStockPcs"`
	StockStatus   string    `db:"-" json:"stockStatus"`
	UpdatedAt     Timestamp `db:"updated_at" json:"updatedAt"`
}

type StockMutationData struct {
	MutationID      string    `db:"mutation_pk" json:"mutationId"`
	TrxType         string    `db:"trx_type" json:"trxType"`
	TrxNo           string    `db:"trx_no" json:"trxNo"`
	ReferenceID     string    `db:"reference_id" json:"referenceId"`
	WarehouseID     string    `db:"warehouse_id" json:"warehouseId"`
	WarehouseName   string    `db:"warehouse_name" json:"warehouseName"`
	ProductID       string    `db:"product_id" json:"productId"`
	ProductSKU      string    `db:"product_sku" json:"productSku"`
	ProductName     string    `db:"product_name" json:"productName"`
	QtyDus          int       `db:"qty_dus" json:"qtyDus"`
	QtyPcs          int       `db:"qty_pcs" json:"qtyPcs"`
	TotalPcs        int       `db:"total_pcs" json:"totalPcs"`
	BalanceAfterPcs int       `db:"balance_after_pcs" json:"balanceAfterPcs"`
	CreatedAt       Timestamp `db:"created_at" json:"createdAt"`
}

// StockFilter selects current balances. Without a warehouse or product the
// result is one row per product, summed over all warehouses.
type StockFilter struct {
	ListRequest
	WarehouseID string
	ProductID   string
}

type StockMutationFilter struct {
	Source      string
	ProductID   string
	WarehouseID string
	StartDate   string
	EndDate     string
	Page        int
	Limit       int
}
