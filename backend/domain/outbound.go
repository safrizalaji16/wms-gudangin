package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type OutboundHeader struct {
	TrxOutPK           string         `db:"trx_out_pk"`
	TrxOutNo           string         `db:"trx_out_no"`
	WhsID              string         `db:"whs_id"`
	WarehouseName      string         `db:"warehouse_name"`
	TrxOutDate         sql.NullTime   `db:"trx_out_date"`
	TrxOutSupplID      string         `db:"trx_out_suppl_id"`
	CustomerName       string         `db:"customer_name"`
	TrxOutNotes        string         `db:"trx_out_notes"`
	Status             string         `db:"status"`
	CancelledAt        sql.NullTime   `db:"cancelled_at"`
	CancelledBy        sql.NullString `db:"cancelled_by"`
	CancellationReason string         `db:"cancellation_reason"`
	CreatedAt          sql.NullTime   `db:"created_at"`
	UpdatedAt          sql.NullTime   `db:"updated_at"`
}

type OutboundDetail struct {
	TrxOutDPK        string       `db:"trx_out_d_pk"`
	TrxOutIDF        string       `db:"trx_out_idf"`
	TrxOutDProductID string       `db:"trx_out_d_product_id"`
	ProductSKU       string       `db:"product_sku"`
	ProductName      string       `db:"product_name"`
	PcsPerDus        int          `db:"pcs_per_dus"`
	TrxOutDQtyDus    int          `db:"trx_out_d_qty_dus"`
	TrxOutDQtyPcs    int          `db:"trx_out_d_qty_pcs"`
	TotalPcs         int          `db:"total_pcs"`
	CreatedAt        sql.NullTime `db:"created_at"`
	UpdatedAt        sql.NullTime `db:"updated_at"`
}

type OutboundRepository interface {
	GetAllHeader(ctx context.Context) ([]OutboundHeader, error)
	GetPaginatedHeader(ctx context.Context, filter dto.ListRequest) ([]OutboundHeader, int, error)
	GetHeaderByID(ctx context.Context, id string) (OutboundHeader, error)
	CreateHeader(ctx context.Context, tx Transaction, header *OutboundHeader) error
	UpdateHeaderStatus(ctx context.Context, tx Transaction, header *OutboundHeader) error
	DeleteHeader(ctx context.Context, id string) error

	GetDetailsByHeaderID(ctx context.Context, headerID string) ([]OutboundDetail, error)
	GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) ([]OutboundDetail, error)
	CreateDetail(ctx context.Context, tx Transaction, detail *OutboundDetail) error
	DeleteDetail(ctx context.Context, id string) error
}

type OutboundService interface {
	Index(ctx context.Context) ([]dto.OutboundHeaderData, error)
	IndexPaginated(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.OutboundHeaderData], error)
	Show(ctx context.Context, id string) (dto.OutboundHeaderData, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateOutboundRequest) error
	Cancel(ctx context.Context, auth AuthUser, req dto.CancelTransactionRequest) error
	Delete(ctx context.Context, id string) error
}
