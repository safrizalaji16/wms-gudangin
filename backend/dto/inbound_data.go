package dto

import "database/sql"

type InboundHeaderData struct {
	TrxInPK            string       `json:"trxInPK"`
	TrxInNo            string       `json:"trxInNo"`
	WhsID              string       `json:"whsId"`
	WarehouseName      string       `json:"warehouseName"`
	TrxInDate          sql.NullTime `json:"trxInDate"`
	TrxInSupplID       string       `json:"trxInSupplId"`
	SupplierName       string       `json:"supplierName"`
	TrxInNotes         string       `json:"trxInNotes"`
	Status             string       `json:"status"`
	CancellationReason string       `json:"cancellationReason,omitempty"`
	CreatedAt          sql.NullTime `json:"createdAt"`
	UpdatedAt          sql.NullTime `json:"updatedAt"`

	Details []InboundDetailData `json:"details"`
}

type InboundDetailData struct {
	TrxInDPK        string       `json:"trxInDPK"`
	TrxInIDF        string       `json:"trxInIDF"`
	TrxInDProductID string       `json:"trxInDProductId"`
	ProductSKU      string       `json:"productSku"`
	ProductName     string       `json:"productName"`
	PcsPerDus       int          `json:"pcsPerDus"`
	TrxInDQtyDus    int          `json:"trxInDQtyDus"`
	TrxInDQtyPcs    int          `json:"trxInDQtyPcs"`
	TotalPcs        int          `json:"totalPcs"`
	CreatedAt       sql.NullTime `json:"createdAt"`
	UpdatedAt       sql.NullTime `json:"updatedAt"`
}

type CreateInboundRequest struct {
	TrxInNo      string `json:"trxInNo" validate:"required"`
	WhsID        string `json:"whsId" validate:"required"`
	TrxInDate    string `json:"trxInDate" validate:"required"` // format: yyyy-mm-dd
	TrxInSupplID string `json:"trxInSupplId" validate:"required"`
	TrxInNotes   string `json:"trxInNotes"`

	Details []CreateInboundDetailRequest `json:"details" validate:"required,dive"`
}

type CreateInboundDetailRequest struct {
	TrxInDProductID string `json:"trxInDProductId" validate:"required"`
	TrxInDQtyDus    int    `json:"trxInDQtyDus"`
	TrxInDQtyPcs    int    `json:"trxInDQtyPcs"`
}
