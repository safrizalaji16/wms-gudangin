package repository

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type outboundRepository struct {
	db *goqu.Database
}

func NewOutbound(con *sql.DB) domain.OutboundRepository {
	return &outboundRepository{db: goqu.New(goquDialect, con)}
}

var outboundSortColumns = map[string]string{
	"trxOutNo":      "h.trx_out_no",
	"trxOutDate":    "h.trx_out_date",
	"customerName":  "c.customer_name",
	"warehouseName": "w.whs_name",
	"status":        "h.status",
	"createdAt":     "h.created_at",
}

func (r outboundRepository) GetPaginatedHeader(ctx context.Context, filter dto.TransactionFilter) ([]domain.OutboundHeader, int, error) {
	dataset := r.outboundHeaders()
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "h.trx_out_no", "c.customer_name"))
	}
	if filter.WarehouseID != "" {
		dataset = dataset.Where(goqu.I("h.whs_id").Eq(filter.WarehouseID))
	}
	if filter.Status != "" {
		dataset = dataset.Where(goqu.I("h.status").Eq(filter.Status))
	}
	if filter.StartDate != "" {
		dataset = dataset.Where(goqu.I("h.trx_out_date").Gte(filter.StartDate))
	}
	if filter.EndDate != "" {
		dataset = dataset.Where(goqu.I("h.trx_out_date").Lte(filter.EndDate))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter.ListRequest, outboundSortColumns, goqu.I("h.created_at").Desc(), "h.trx_out_pk")
	var result []domain.OutboundHeader
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r outboundRepository) GetHeaderByID(ctx context.Context, id string) (domain.OutboundHeader, error) {
	var result domain.OutboundHeader
	_, err := r.outboundHeaders().Where(goqu.I("h.trx_out_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r outboundRepository) CreateHeader(ctx context.Context, tx domain.Transaction, header *domain.OutboundHeader) error {
	_, err := execInTransaction(ctx, tx,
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

// UpdateHeaderStatus only changes a transaction that is still active, so of two
// concurrent cancellations exactly one succeeds.
func (r outboundRepository) UpdateHeaderStatus(ctx context.Context, tx domain.Transaction, header *domain.OutboundHeader) error {
	result, err := execInTransaction(ctx, tx,
		`UPDATE outbound_headers
		 SET status = $1, cancelled_at = $2, cancelled_by = $3, cancellation_reason = $4, updated_at = $5
		 WHERE trx_out_pk = $6 AND status = 'ACTIVE'`,
		header.Status,
		nullTimeValue(header.CancelledAt),
		nullStringValue(header.CancelledBy),
		header.CancellationReason,
		header.UpdatedAt.Time,
		header.TrxOutPK,
	)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return util.Conflict("Transaksi sudah dibatalkan")
	}
	return nil
}

func (r outboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) ([]domain.OutboundDetail, error) {
	return r.GetDetailsByHeaderIDs(ctx, []string{headerID})
}

func (r outboundRepository) GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) ([]domain.OutboundDetail, error) {
	if len(headerIDs) == 0 {
		return nil, nil
	}
	var result []domain.OutboundDetail
	err := r.db.From(goqu.T("outbound_details").As("d")).
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("d.trx_out_d_product_id")))).
		Where(goqu.I("d.trx_out_idf").In(headerIDs)).
		Order(goqu.I("p.product_name").Asc(), goqu.I("d.trx_out_d_pk").Asc()).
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
		).
		ScanStructsContext(ctx, &result)
	return result, translateError(err)
}

func (r outboundRepository) CreateDetail(ctx context.Context, tx domain.Transaction, detail *domain.OutboundDetail) error {
	_, err := execInTransaction(ctx, tx,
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

func (r outboundRepository) outboundHeaders() *goqu.SelectDataset {
	return r.db.From(goqu.T("outbound_headers").As("h")).
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("h.whs_id")))).
		LeftJoin(goqu.T("customers").As("c"), goqu.On(goqu.I("c.customer_pk").Eq(goqu.I("h.trx_out_suppl_id")))).
		Select(
			goqu.I("h.trx_out_pk"),
			goqu.I("h.trx_out_no"),
			goqu.I("h.whs_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("h.trx_out_date"),
			goqu.I("h.trx_out_suppl_id"),
			goqu.I("c.customer_name"),
			textOrEmpty("h.trx_out_notes").As("trx_out_notes"),
			goqu.I("h.status"),
			goqu.I("h.cancelled_at"),
			goqu.I("h.cancelled_by"),
			textOrEmpty("h.cancellation_reason").As("cancellation_reason"),
			goqu.I("h.created_at"),
			goqu.I("h.updated_at"),
		)
}
