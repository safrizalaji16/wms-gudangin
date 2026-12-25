package dto

type CreateStockAdjustmentRequest struct {
	AdjustmentNo string                             `json:"adjustmentNo" validate:"required,max=100"`
	WarehouseID  string                             `json:"warehouseId" validate:"required,uuid"`
	Note         string                             `json:"note"`
	Items        []CreateStockAdjustmentItemRequest `json:"items" validate:"required,min=1,max=200,dive"`
}

type CreateStockAdjustmentItemRequest struct {
	ProductID string `json:"productId" validate:"required,uuid"`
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
	CreatedAt      Timestamp                 `json:"createdAt"`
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
