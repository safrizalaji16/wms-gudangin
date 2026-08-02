package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type outboundRepository struct {
	con *sql.DB
	db  *goqu.Database
}

func NewOutbound(con *sql.DB) domain.OutboundRepository {
	return &outboundRepository{
		con: con,
		db:  goqu.New("default", con),
	}
}

// ======================================
// HEADER
// ======================================

func (r outboundRepository) GetAllHeader(ctx context.Context) (result []domain.OutboundHeader, err error) {
	dataset := outboundHeaderDataset(r.db.From(goqu.T("outbound_headers").As("o")))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r outboundRepository) GetPaginatedHeader(ctx context.Context, filter dto.ListRequest) ([]domain.OutboundHeader, int, error) {
	dataset := outboundHeaderDataset(r.db.From(goqu.T("outbound_headers").As("o"))).
		Order(goqu.I("o.created_at").Desc())
	countDataset := r.db.From("outbound_headers")

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.HasPagination() {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.OutboundHeader
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (r outboundRepository) GetHeaderByID(ctx context.Context, id string) (result domain.OutboundHeader, err error) {
	dataset := outboundHeaderDataset(r.db.From(goqu.T("outbound_headers").As("o"))).
		Where(goqu.I("o.trx_out_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r outboundRepository) CreateHeader(ctx context.Context, tx domain.Transaction, header *domain.OutboundHeader) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO outbound_headers
		 (trx_out_pk, trx_out_no, whs_id, trx_out_date, trx_out_suppl_id, trx_out_notes, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		header.TrxOutPK,
		header.TrxOutNo,
		header.WhsID,
		header.TrxOutDate.Time,
		header.TrxOutSupplID,
		header.TrxOutNotes,
		header.Status,
		header.CreatedAt.Time,
		header.UpdatedAt.Time,
	)
	return err
}

func (r outboundRepository) UpdateHeaderStatus(ctx context.Context, tx domain.Transaction, header *domain.OutboundHeader) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`UPDATE outbound_headers
		 SET status = $1, cancelled_at = $2, cancelled_by = $3, cancellation_reason = $4, updated_at = $5
		 WHERE trx_out_pk = $6`,
		header.Status,
		nullTimeValue(header.CancelledAt),
		nullStringValue(header.CancelledBy),
		header.CancellationReason,
		header.UpdatedAt.Time,
		header.TrxOutPK,
	)
	return err
}

func (r outboundRepository) DeleteHeader(ctx context.Context, id string) error {
	executor := r.db.Delete("outbound_headers").Where(goqu.C("trx_out_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

// ======================================
// DETAIL
// ======================================

func (r outboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) (result []domain.OutboundDetail, err error) {
	dataset := outboundDetailDataset(r.db.From(goqu.T("outbound_details").As("d"))).
		Where(goqu.I("d.trx_out_idf").Eq(headerID))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r outboundRepository) GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) (result []domain.OutboundDetail, err error) {
	if len(headerIDs) == 0 {
		return []domain.OutboundDetail{}, nil
	}
	dataset := outboundDetailDataset(r.db.From(goqu.T("outbound_details").As("d"))).
		Where(goqu.I("d.trx_out_idf").In(headerIDs))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func outboundHeaderDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("o.whs_id")))).
		LeftJoin(goqu.T("customers").As("c"), goqu.On(goqu.I("c.customer_pk").Eq(goqu.I("o.trx_out_suppl_id")))).
		Select(
			goqu.I("o.trx_out_pk"),
			goqu.I("o.trx_out_no"),
			goqu.I("o.whs_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("o.trx_out_date"),
			goqu.I("o.trx_out_suppl_id"),
			goqu.I("c.customer_name"),
			goqu.I("o.trx_out_notes"),
			goqu.I("o.status"),
			goqu.I("o.cancelled_at"),
			goqu.I("o.cancelled_by"),
			goqu.I("o.cancellation_reason"),
			goqu.I("o.created_at"),
			goqu.I("o.updated_at"),
		)
}

func outboundDetailDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("d.trx_out_d_product_id")))).
		Select(
			goqu.I("d.trx_out_d_pk"),
			goqu.I("d.trx_out_idf"),
			goqu.I("d.trx_out_d_product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name"),
			goqu.I("p.pcs_per_dus"),
			goqu.I("d.trx_out_d_qty_dus"),
			goqu.I("d.trx_out_d_qty_pcs"),
			goqu.I("d.total_pcs"),
			goqu.I("d.created_at"),
			goqu.I("d.updated_at"),
		)
}

func (r outboundRepository) CreateDetail(ctx context.Context, tx domain.Transaction, detail *domain.OutboundDetail) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO outbound_details
		 (trx_out_d_pk, trx_out_idf, trx_out_d_product_id, trx_out_d_qty_dus, trx_out_d_qty_pcs, total_pcs, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		detail.TrxOutDPK,
		detail.TrxOutIDF,
		detail.TrxOutDProductID,
		detail.TrxOutDQtyDus,
		detail.TrxOutDQtyPcs,
		detail.TotalPcs,
		detail.CreatedAt.Time,
		detail.UpdatedAt.Time,
	)
	return err
}

func (r outboundRepository) DeleteDetail(ctx context.Context, id string) error {
	executor := r.db.Delete("outbound_details").Where(goqu.C("trx_out_d_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
