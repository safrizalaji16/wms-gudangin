package dto

import "database/sql"

type OutboundHeaderData struct {
	TrxOutPK      string       `json:"trxOutPK"`
	TrxOutNo      string       `json:"trxOutNo"`
	WhsID         string       `json:"whsId"`
	TrxOutDate    sql.NullTime `json:"trxOutDate"`
	TrxOutSupplID string       `json:"trxOutSupplId"`
	TrxOutNotes   string       `json:"trxOutNotes"`
	CreatedAt     sql.NullTime `json:"createdAt"`
	UpdatedAt     sql.NullTime `json:"updatedAt"`

	Details []OutboundDetailData `json:"details"`
}

type OutboundDetailData struct {
	TrxOutDPK        string       `json:"trxOutDPK"`
	TrxOutIDF        string       `json:"trxOutIDF"`
	TrxOutDProductID string       `json:"trxOutDProductId"`
	TrxOutDQtyDus    int          `json:"trxOutDQtyDus"`
	TrxOutDQtyPcs    int          `json:"trxOutDQtyPcs"`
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
	TrxOutDQtyDus    int    `json:"trxOutDQtyDus" validate:"required"`
	TrxOutDQtyPcs    int    `json:"trxOutDQtyPcs" validate:"required"`
}
