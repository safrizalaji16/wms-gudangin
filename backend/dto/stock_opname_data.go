package dto

type CreateStockOpnameRequest struct {
	OpnameNo    string                         `json:"opnameNo" validate:"required,max=96"`
	WarehouseID string                         `json:"warehouseId" validate:"required,uuid"`
	Note        string                         `json:"note"`
	Items       []CreateStockOpnameItemRequest `json:"items" validate:"required,min=1,max=200,dive"`
}

type CreateStockOpnameItemRequest struct {
	ProductID  string `json:"productId" validate:"required,uuid"`
	CountedPcs int    `json:"countedPcs" validate:"min=0"`
}

type StockOpnameData struct {
	OpnameID       string                `json:"opnameId"`
	OpnameNo       string                `json:"opnameNo"`
	WarehouseID    string                `json:"warehouseId"`
	WarehouseName  string                `json:"warehouseName"`
	Status         string                `json:"status"`
	Note           string                `json:"note,omitempty"`
	CreatedBy      string                `json:"createdBy,omitempty"`
	CreatedByName  string                `json:"createdByName,omitempty"`
	CreatedByEmail string                `json:"createdByEmail,omitempty"`
	CreatedAt      Timestamp             `json:"createdAt"`
	Items          []StockOpnameItemData `json:"items"`
}

type StockOpnameItemData struct {
	OpnameItemID  string `json:"opnameItemId,omitempty"`
	ProductID     string `json:"productId"`
	ProductSKU    string `json:"productSku"`
	ProductName   string `json:"productName"`
	SystemPcs     int    `json:"systemPcs"`
	CountedPcs    int    `json:"countedPcs"`
	DifferencePcs int    `json:"differencePcs"`
	AdjustmentID  string `json:"adjustmentId,omitempty"`
}
