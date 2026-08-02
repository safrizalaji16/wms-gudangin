package dto

import "database/sql"

type CreateStockAdjustmentRequest struct {
	AdjustmentNo string                             `json:"adjustmentNo" validate:"required"`
	WarehouseID  string                             `json:"warehouseId" validate:"required"`
	Note         string                             `json:"note"`
	Items        []CreateStockAdjustmentItemRequest `json:"items" validate:"required,dive"`
}

type CreateStockAdjustmentItemRequest struct {
	ProductID string `json:"productId" validate:"required"`
	QtyPcs    int    `json:"qtyPcs"`
}

type StockAdjustmentData struct {
	AdjustmentID   string                    `json:"adjustmentId"`
	AdjustmentNo   string                    `json:"adjustmentNo"`
	WarehouseID    string                    `json:"warehouseId"`
	WarehouseName  string                    `json:"warehouseName"`
	Note           string                    `json:"note,omitempty"`
	CreatedBy      string                    `json:"createdBy,omitempty"`
	CreatedByName  string                    `json:"createdByName,omitempty"`
	CreatedByEmail string                    `json:"createdByEmail,omitempty"`
	CreatedAt      sql.NullTime              `json:"createdAt,omitempty"`
	Items          []StockAdjustmentItemData `json:"items"`
}

type StockAdjustmentItemData struct {
	AdjustmentItemID string `json:"adjustmentItemId,omitempty"`
	ProductID        string `json:"productId"`
	ProductSKU       string `json:"productSku"`
	ProductName      string `json:"productName"`
	QtyPcs           int    `json:"qtyPcs"`
	BalanceAfterPcs  int    `json:"balanceAfterPcs"`
}
