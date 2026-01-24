package domain

import (
	"backend/dto"
	"context"
	"database/sql"
)

type OutboundHeader struct {
	TrxOutPK      string       `db:"trx_out_pk"`
	TrxOutNo      string       `db:"trx_out_no"`
	WhsID         string       `db:"whs_id"`
	TrxOutDate    sql.NullTime `db:"trx_out_date"`
	TrxOutSupplID string       `db:"trx_out_suppl_id"`
	TrxOutNotes   string       `db:"trx_out_notes"`
	CreatedAt     sql.NullTime `db:"created_at"`
	UpdatedAt     sql.NullTime `db:"updated_at"`
}

type OutboundDetail struct {
	TrxOutDPK        string       `db:"trx_out_d_pk"`
	TrxOutIDF        string       `db:"trx_out_idf"`
	TrxOutDProductID string       `db:"trx_out_d_product_id"`
	TrxOutDQtyDus    int          `db:"trx_out_d_qty_dus"`
	TrxOutDQtyPcs    int          `db:"trx_out_d_qty_pcs"`
	CreatedAt        sql.NullTime `db:"created_at"`
	UpdatedAt        sql.NullTime `db:"updated_at"`
}

type OutboundRepository interface {
	// Header
	GetAllHeader(ctx context.Context) ([]OutboundHeader, error)
	GetHeaderByID(ctx context.Context, id string) (OutboundHeader, error)
	CreateHeader(ctx context.Context, header *OutboundHeader) error
	DeleteHeader(ctx context.Context, id string) error

	// Detail
	GetDetailsByHeaderID(ctx context.Context, headerID string) ([]OutboundDetail, error)
	CreateDetail(ctx context.Context, detail *OutboundDetail) error
	DeleteDetail(ctx context.Context, id string) error
}

type OutboundService interface {
	Index(ctx context.Context) ([]dto.OutboundHeaderData, error)
	Show(ctx context.Context, id string) (dto.OutboundHeaderData, error)
	Create(ctx context.Context, req dto.CreateOutboundRequest) error
	Delete(ctx context.Context, id string) error
}
