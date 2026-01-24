package dto

import "database/sql"

type StockData struct {
	WarehouseID string       `json:"warehouseId"`
	ProductID   string       `json:"productId"`
	ProductName string       `json:"productName"`
	QtyDus      int          `json:"qtyDus"`
	QtyPcs      int          `json:"qtyPcs"`
	UpdatedAt   sql.NullTime `json:"updatedAt"`
}

type StockMutationData struct {
	TrxType     string       `json:"trxType"` // inbound / outbound
	TrxNo       string       `json:"trxNo"`
	WarehouseID string       `json:"warehouseId"`
	ProductID   string       `json:"productId"`
	QtyDus      int          `json:"qtyDus"`
	QtyPcs      int          `json:"qtyPcs"`
	CreatedAt   sql.NullTime `json:"createdAt"`
}

// filter mutasi
type StockMutationFilter struct {
	ProductID   string
	WarehouseID string
	StartDate   string
	EndDate     string
}
