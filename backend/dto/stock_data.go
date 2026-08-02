package dto

import (
	"database/sql"
)

type StockData struct {
	ProductID     string       `db:"product_id" json:"productId"`
	ProductSKU    string       `db:"product_sku" json:"productSku"`
	ProductName   string       `db:"product_name" json:"productName"`
	WarehouseID   string       `db:"warehouse_id" json:"warehouseId"`
	WarehouseName string       `db:"warehouse_name" json:"warehouseName"`
	QtyDus        int          `db:"qty_dus" json:"qtyDus"`
	QtyPcs        int          `db:"qty_pcs" json:"qtyPcs"`
	TotalPcs      int          `db:"total_pcs" json:"totalPcs"`
	UpdatedAt     sql.NullTime `db:"updated_at" json:"updatedAt"`
}

type StockMutationData struct {
	TrxType         string       `db:"trx_type" json:"trxType"`
	TrxNo           string       `db:"trx_no" json:"trxNo"`
	ReferenceID     string       `db:"reference_id" json:"referenceId"`
	WarehouseID     string       `db:"warehouse_id" json:"warehouseId"`
	WarehouseName   string       `db:"warehouse_name" json:"warehouseName"`
	ProductID       string       `db:"product_id" json:"productId"`
	ProductSKU      string       `db:"product_sku" json:"productSku"`
	ProductName     string       `db:"product_name" json:"productName"`
	QtyDus          int          `db:"qty_dus" json:"qtyDus"`
	QtyPcs          int          `db:"qty_pcs" json:"qtyPcs"`
	TotalPcs        int          `db:"total_pcs" json:"totalPcs"`
	BalanceAfterPcs int          `db:"balance_after_pcs" json:"balanceAfterPcs"`
	CreatedAt       sql.NullTime `db:"created_at" json:"createdAt"`
}

type StockMutationFilter struct {
	ProductID   string
	WarehouseID string
	StartDate   string
	EndDate     string
	Page        int
	Limit       int
}
