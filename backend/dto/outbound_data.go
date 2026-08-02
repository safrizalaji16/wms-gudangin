package dto

import "database/sql"

type OutboundHeaderData struct {
	TrxOutPK           string       `json:"trxOutPK"`
	TrxOutNo           string       `json:"trxOutNo"`
	WhsID              string       `json:"whsId"`
	WarehouseName      string       `json:"warehouseName"`
	TrxOutDate         sql.NullTime `json:"trxOutDate"`
	TrxOutSupplID      string       `json:"trxOutSupplId"`
	CustomerName       string       `json:"customerName"`
	TrxOutNotes        string       `json:"trxOutNotes"`
	Status             string       `json:"status"`
	CancellationReason string       `json:"cancellationReason,omitempty"`
	CreatedAt          sql.NullTime `json:"createdAt"`
	UpdatedAt          sql.NullTime `json:"updatedAt"`

	Details []OutboundDetailData `json:"details"`
}

type OutboundDetailData struct {
	TrxOutDPK        string       `json:"trxOutDPK"`
	TrxOutIDF        string       `json:"trxOutIDF"`
	TrxOutDProductID string       `json:"trxOutDProductId"`
	ProductSKU       string       `json:"productSku"`
	ProductName      string       `json:"productName"`
	PcsPerDus        int          `json:"pcsPerDus"`
	TrxOutDQtyDus    int          `json:"trxOutDQtyDus"`
	TrxOutDQtyPcs    int          `json:"trxOutDQtyPcs"`
	TotalPcs         int          `json:"totalPcs"`
	CreatedAt        sql.NullTime `json:"createdAt"`
	UpdatedAt        sql.NullTime `json:"updatedAt"`
}

type CreateOutboundRequest struct {
	TrxOutNo      string `json:"trxOutNo" validate:"required"`
	WhsID         string `json:"whsId" validate:"required"`
	TrxOutDate    string `json:"trxOutDate" validate:"required"` // yyyy-mm-dd
	TrxOutSupplID string `json:"trxOutSupplId" validate:"required"`
	TrxOutNotes   string `json:"trxOutNotes"`

	Details []CreateOutboundDetailRequest `json:"details" validate:"required,dive"`
}

type CreateOutboundDetailRequest struct {
	TrxOutDProductID string `json:"trxOutDProductId" validate:"required"`
	TrxOutDQtyDus    int    `json:"trxOutDQtyDus"`
	TrxOutDQtyPcs    int    `json:"trxOutDQtyPcs"`
}
