package dto

type OutboundHeaderData struct {
	TrxOutPK           string    `json:"trxOutPK"`
	TrxOutNo           string    `json:"trxOutNo"`
	WhsID              string    `json:"whsId"`
	WarehouseName      string    `json:"warehouseName"`
	TrxOutDate         Date      `json:"trxOutDate"`
	TrxOutSupplID      string    `json:"trxOutSupplId"`
	CustomerName       string    `json:"customerName"`
	TrxOutNotes        string    `json:"trxOutNotes"`
	Status             string    `json:"status"`
	CancellationReason string    `json:"cancellationReason,omitempty"`
	CancelledAt        Timestamp `json:"cancelledAt"`
	CreatedAt          Timestamp `json:"createdAt"`
	UpdatedAt          Timestamp `json:"updatedAt"`

	Details []OutboundDetailData `json:"details"`
}

type OutboundDetailData struct {
	TrxOutDPK        string    `json:"trxOutDPK"`
	TrxOutIDF        string    `json:"trxOutIDF"`
	TrxOutDProductID string    `json:"trxOutDProductId"`
	ProductSKU       string    `json:"productSku"`
	ProductName      string    `json:"productName"`
	PcsPerDus        int       `json:"pcsPerDus"`
	TrxOutDQtyDus    int       `json:"trxOutDQtyDus"`
	TrxOutDQtyPcs    int       `json:"trxOutDQtyPcs"`
	TotalPcs         int       `json:"totalPcs"`
	CreatedAt        Timestamp `json:"createdAt"`
	UpdatedAt        Timestamp `json:"updatedAt"`
}

type CreateOutboundRequest struct {
	TrxOutNo      string `json:"trxOutNo" validate:"required,max=100"`
	WhsID         string `json:"whsId" validate:"required,uuid"`
	TrxOutDate    string `json:"trxOutDate" validate:"required"` // yyyy-mm-dd
	TrxOutSupplID string `json:"trxOutSupplId" validate:"required,uuid"`
	TrxOutNotes   string `json:"trxOutNotes" validate:"max=255"`

	Details []CreateOutboundDetailRequest `json:"details" validate:"required,min=1,max=200,dive"`
}

type CreateOutboundDetailRequest struct {
	TrxOutDProductID string `json:"trxOutDProductId" validate:"required,uuid"`
	TrxOutDQtyDus    int    `json:"trxOutDQtyDus" validate:"min=0"`
	TrxOutDQtyPcs    int    `json:"trxOutDQtyPcs" validate:"min=0"`
}
