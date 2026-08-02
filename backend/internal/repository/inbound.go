package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type inboundRepository struct {
	con *sql.DB
	db  *goqu.Database
}

func NewInbound(con *sql.DB) domain.InboundRepository {
	return &inboundRepository{
		con: con,
		db:  goqu.New("default", con),
	}
}

func (r inboundRepository) GetAllHeader(ctx context.Context) (result []domain.InboundHeader, err error) {
	dataset := inboundHeaderDataset(r.db.From(goqu.T("inbound_headers").As("i")))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r inboundRepository) GetPaginatedHeader(ctx context.Context, filter dto.ListRequest) ([]domain.InboundHeader, int, error) {
	dataset := inboundHeaderDataset(r.db.From(goqu.T("inbound_headers").As("i"))).
		Order(goqu.I("i.created_at").Desc())
	countDataset := r.db.From("inbound_headers")

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.HasPagination() {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.InboundHeader
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (r inboundRepository) GetHeaderByID(ctx context.Context, id string) (result domain.InboundHeader, err error) {
	dataset := inboundHeaderDataset(r.db.From(goqu.T("inbound_headers").As("i"))).
		Where(goqu.I("i.trx_in_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r inboundRepository) CreateHeader(ctx context.Context, tx domain.Transaction, header *domain.InboundHeader) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO inbound_headers
		 (trx_in_pk, trx_in_no, whs_id, trx_in_date, trx_in_suppl_id, trx_in_notes, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		header.TrxInPK,
		header.TrxInNo,
		header.WhsID,
		header.TrxInDate.Time,
		header.TrxInSupplID,
		header.TrxInNotes,
		header.Status,
		header.CreatedAt.Time,
		header.UpdatedAt.Time,
	)
	return err
}

func (r inboundRepository) UpdateHeaderStatus(ctx context.Context, tx domain.Transaction, header *domain.InboundHeader) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`UPDATE inbound_headers
		 SET status = $1, cancelled_at = $2, cancelled_by = $3, cancellation_reason = $4, updated_at = $5
		 WHERE trx_in_pk = $6`,
		header.Status,
		nullTimeValue(header.CancelledAt),
		nullStringValue(header.CancelledBy),
		header.CancellationReason,
		header.UpdatedAt.Time,
		header.TrxInPK,
	)
	return err
}

func (r inboundRepository) DeleteHeader(ctx context.Context, id string) error {
	executor := r.db.Delete("inbound_headers").Where(goqu.C("trx_in_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (r inboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) (result []domain.InboundDetail, err error) {
	dataset := inboundDetailDataset(r.db.From(goqu.T("inbound_details").As("d"))).
		Where(goqu.I("d.trx_in_idf").Eq(headerID))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (r inboundRepository) GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) (result []domain.InboundDetail, err error) {
	if len(headerIDs) == 0 {
		return []domain.InboundDetail{}, nil
	}
	dataset := inboundDetailDataset(r.db.From(goqu.T("inbound_details").As("d"))).
		Where(goqu.I("d.trx_in_idf").In(headerIDs))
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func inboundHeaderDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("i.whs_id")))).
		LeftJoin(goqu.T("suppliers").As("s"), goqu.On(goqu.I("s.supplier_pk").Eq(goqu.I("i.trx_in_suppl_id")))).
		Select(
			goqu.I("i.trx_in_pk"),
			goqu.I("i.trx_in_no"),
			goqu.I("i.whs_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("i.trx_in_date"),
			goqu.I("i.trx_in_suppl_id"),
			goqu.I("s.supplier_name"),
			goqu.I("i.trx_in_notes"),
			goqu.I("i.status"),
			goqu.I("i.cancelled_at"),
			goqu.I("i.cancelled_by"),
			goqu.I("i.cancellation_reason"),
			goqu.I("i.created_at"),
			goqu.I("i.updated_at"),
		)
}

func inboundDetailDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("d.trx_in_d_product_id")))).
		Select(
			goqu.I("d.trx_in_d_pk"),
			goqu.I("d.trx_in_idf"),
			goqu.I("d.trx_in_d_product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name"),
			goqu.I("p.pcs_per_dus"),
			goqu.I("d.trx_in_d_qty_dus"),
			goqu.I("d.trx_in_d_qty_pcs"),
			goqu.I("d.total_pcs"),
			goqu.I("d.created_at"),
			goqu.I("d.updated_at"),
		)
}

func (r inboundRepository) CreateDetail(ctx context.Context, tx domain.Transaction, detail *domain.InboundDetail) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO inbound_details
		 (trx_in_d_pk, trx_in_idf, trx_in_d_product_id, trx_in_d_qty_dus, trx_in_d_qty_pcs, total_pcs, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		detail.TrxInDPK,
		detail.TrxInIDF,
		detail.TrxInDProductID,
		detail.TrxInDQtyDus,
		detail.TrxInDQtyPcs,
		detail.TotalPcs,
		detail.CreatedAt.Time,
		detail.UpdatedAt.Time,
	)
	return err
}

func (r inboundRepository) DeleteDetail(ctx context.Context, id string) error {
	executor := r.db.Delete("inbound_details").Where(goqu.C("trx_in_d_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
