package dto

import "database/sql"

type InboundHeaderData struct {
	TrxInPK      string       `json:"trxInPK"`
	TrxInNo      string       `json:"trxInNo"`
	WhsID        string       `json:"whsId"`
	TrxInDate    sql.NullTime `json:"trxInDate"`
	TrxInSupplID string       `json:"trxInSupplId"`
	TrxInNotes   string       `json:"trxInNotes"`
	CreatedAt    sql.NullTime `json:"createdAt"`
	UpdatedAt    sql.NullTime `json:"updatedAt"`

	Details []InboundDetailData `json:"details"`
}

type InboundDetailData struct {
	TrxInDPK        string       `json:"trxInDPK"`
	TrxInIDF        string       `json:"trxInIDF"`
	TrxInDProductID string       `json:"trxInDProductId"`
	TrxInDQtyDus    int          `json:"trxInDQtyDus"`
	TrxInDQtyPcs    int          `json:"trxInDQtyPcs"`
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
	TrxInDQtyDus    int    `json:"trxInDQtyDus" validate:"required"`
	TrxInDQtyPcs    int    `json:"trxInDQtyPcs" validate:"required"`
}
