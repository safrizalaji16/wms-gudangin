package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

const (
	TrxStatusActive    = "ACTIVE"
	TrxStatusCancelled = "CANCELLED"
)

type InboundHeader struct {
	TrxInPK            string         `db:"trx_in_pk"`
	TrxInNo            string         `db:"trx_in_no"`
	WhsID              string         `db:"whs_id"`
	WarehouseName      string         `db:"warehouse_name"`
	TrxInDate          sql.NullTime   `db:"trx_in_date"`
	TrxInSupplID       string         `db:"trx_in_suppl_id"`
	SupplierName       string         `db:"supplier_name"`
	TrxInNotes         string         `db:"trx_in_notes"`
	Status             string         `db:"status"`
	CancelledAt        sql.NullTime   `db:"cancelled_at"`
	CancelledBy        sql.NullString `db:"cancelled_by"`
	CancellationReason string         `db:"cancellation_reason"`
	CreatedAt          sql.NullTime   `db:"created_at"`
	UpdatedAt          sql.NullTime   `db:"updated_at"`
}

type InboundDetail struct {
	TrxInDPK        string       `db:"trx_in_d_pk"`
	TrxInIDF        string       `db:"trx_in_idf"`
	TrxInDProductID string       `db:"trx_in_d_product_id"`
	ProductSKU      string       `db:"product_sku"`
	ProductName     string       `db:"product_name"`
	PcsPerDus       int          `db:"pcs_per_dus"`
	TrxInDQtyDus    int          `db:"trx_in_d_qty_dus"`
	TrxInDQtyPcs    int          `db:"trx_in_d_qty_pcs"`
	TotalPcs        int          `db:"total_pcs"`
	CreatedAt       sql.NullTime `db:"created_at"`
	UpdatedAt       sql.NullTime `db:"updated_at"`
}

type InboundRepository interface {
	GetAllHeader(ctx context.Context) ([]InboundHeader, error)
	GetPaginatedHeader(ctx context.Context, filter dto.ListRequest) ([]InboundHeader, int, error)
	GetHeaderByID(ctx context.Context, id string) (InboundHeader, error)
	CreateHeader(ctx context.Context, tx Transaction, header *InboundHeader) error
	UpdateHeaderStatus(ctx context.Context, tx Transaction, header *InboundHeader) error
	DeleteHeader(ctx context.Context, id string) error

	GetDetailsByHeaderID(ctx context.Context, headerID string) ([]InboundDetail, error)
	GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) ([]InboundDetail, error)
	CreateDetail(ctx context.Context, tx Transaction, detail *InboundDetail) error
	DeleteDetail(ctx context.Context, id string) error
}

type InboundService interface {
	Index(ctx context.Context) ([]dto.InboundHeaderData, error)
	IndexPaginated(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.InboundHeaderData], error)
	Show(ctx context.Context, id string) (dto.InboundHeaderData, error)
	Create(ctx context.Context, auth AuthUser, req dto.CreateInboundRequest) error
	Cancel(ctx context.Context, auth AuthUser, req dto.CancelTransactionRequest) error
	Delete(ctx context.Context, id string) error
}
