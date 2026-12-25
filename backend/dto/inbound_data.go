package dto

type InboundHeaderData struct {
	TrxInPK            string    `json:"trxInPK"`
	TrxInNo            string    `json:"trxInNo"`
	WhsID              string    `json:"whsId"`
	WarehouseName      string    `json:"warehouseName"`
	TrxInDate          Date      `json:"trxInDate"`
	TrxInSupplID       string    `json:"trxInSupplId"`
	SupplierName       string    `json:"supplierName"`
	TrxInNotes         string    `json:"trxInNotes"`
	Status             string    `json:"status"`
	CancellationReason string    `json:"cancellationReason,omitempty"`
	CancelledAt        Timestamp `json:"cancelledAt"`
	CreatedAt          Timestamp `json:"createdAt"`
	UpdatedAt          Timestamp `json:"updatedAt"`

	Details []InboundDetailData `json:"details"`
}

type InboundDetailData struct {
	TrxInDPK        string    `json:"trxInDPK"`
	TrxInIDF        string    `json:"trxInIDF"`
	TrxInDProductID string    `json:"trxInDProductId"`
	ProductSKU      string    `json:"productSku"`
	ProductName     string    `json:"productName"`
	PcsPerDus       int       `json:"pcsPerDus"`
	TrxInDQtyDus    int       `json:"trxInDQtyDus"`
	TrxInDQtyPcs    int       `json:"trxInDQtyPcs"`
	TotalPcs        int       `json:"totalPcs"`
	CreatedAt       Timestamp `json:"createdAt"`
	UpdatedAt       Timestamp `json:"updatedAt"`
}

type CreateInboundRequest struct {
	TrxInNo      string `json:"trxInNo" validate:"required,max=100"`
	WhsID        string `json:"whsId" validate:"required,uuid"`
	TrxInDate    string `json:"trxInDate" validate:"required"` // format: yyyy-mm-dd
	TrxInSupplID string `json:"trxInSupplId" validate:"required,uuid"`
	TrxInNotes   string `json:"trxInNotes" validate:"max=255"`

	Details []CreateInboundDetailRequest `json:"details" validate:"required,min=1,max=200,dive"`
}

type CreateInboundDetailRequest struct {
	TrxInDProductID string `json:"trxInDProductId" validate:"required,uuid"`
	TrxInDQtyDus    int    `json:"trxInDQtyDus" validate:"min=0"`
	TrxInDQtyPcs    int    `json:"trxInDQtyPcs" validate:"min=0"`
}
