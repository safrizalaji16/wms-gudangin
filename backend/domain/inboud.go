package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type InboundHeader struct {
	TrxInPK      string       `db:"trx_in_pk"`
	TrxInNo      string       `db:"trx_in_no"`
	WhsID        string       `db:"whs_id"`
	TrxInDate    sql.NullTime `db:"trx_in_date"`
	TrxInSupplID string       `db:"trx_in_suppl_id"`
	TrxInNotes   string       `db:"trx_in_notes"`
	CreatedAt    sql.NullTime `db:"created_at"`
	UpdatedAt    sql.NullTime `db:"updated_at"`
}

type InboundDetail struct {
	TrxInDPK        string       `db:"trx_in_d_pk"`
	TrxInIDF        string       `db:"trx_in_idf"`
	TrxInDProductID string       `db:"trx_in_d_product_id"`
	TrxInDQtyDus    int          `db:"trx_in_d_qty_dus"`
	TrxInDQtyPcs    int          `db:"trx_in_d_qty_pcs"`
	CreatedAt       sql.NullTime `db:"created_at"`
	UpdatedAt       sql.NullTime `db:"updated_at"`
}

type InboundRepository interface {
	// Header
	GetAllHeader(ctx context.Context) ([]InboundHeader, error)
	GetHeaderByID(ctx context.Context, id string) (InboundHeader, error)
	CreateHeader(ctx context.Context, header *InboundHeader) error
	DeleteHeader(ctx context.Context, id string) error

	// Detail
	GetDetailsByHeaderID(ctx context.Context, headerID string) ([]InboundDetail, error)
	CreateDetail(ctx context.Context, detail *InboundDetail) error
	DeleteDetail(ctx context.Context, id string) error
}

type InboundService interface {
	Index(ctx context.Context) ([]dto.InboundHeaderData, error)
	Show(ctx context.Context, id string) (dto.InboundHeaderData, error)
	Create(ctx context.Context, req dto.CreateInboundRequest) error
	Delete(ctx context.Context, id string) error
}
