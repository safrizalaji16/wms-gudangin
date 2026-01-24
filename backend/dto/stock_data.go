package dto

import (
	"database/sql"
)

type StockData struct {
	ProductID   string       `db:"product_id" json:"productId"`
	WarehouseID string       `db:"warehouse_id" json:"warehouseId"`
	ProductName string       `db:"product_name" json:"productName"`
	QtyDus      int          `db:"qty_dus" json:"qtyDus"`
	QtyPcs      int          `db:"qty_pcs" json:"qtyPcs"`
	UpdatedAt   sql.NullTime `db:"updated_at" json:"updatedAt"`
}

type StockMutationData struct {
	TrxType     string       `json:"trxType"`
	TrxNo       string       `json:"trxNo"`
	WarehouseID string       `json:"warehouseId"`
	ProductID   string       `json:"productId"`
	QtyDus      int          `json:"qtyDus"`
	QtyPcs      int          `json:"qtyPcs"`
	CreatedAt   sql.NullTime `json:"createdAt"`
}

type StockMutationFilter struct {
	ProductID   string
	WarehouseID string
	StartDate   string
	EndDate     string
}
