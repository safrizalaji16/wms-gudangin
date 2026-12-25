package repository

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type inboundRepository struct {
	db *goqu.Database
}

func NewInbound(con *sql.DB) domain.InboundRepository {
	return &inboundRepository{db: goqu.New(goquDialect, con)}
}

var inboundSortColumns = map[string]string{
	"trxInNo":       "h.trx_in_no",
	"trxInDate":     "h.trx_in_date",
	"supplierName":  "s.supplier_name",
	"warehouseName": "w.whs_name",
	"status":        "h.status",
	"createdAt":     "h.created_at",
}

func (r inboundRepository) GetPaginatedHeader(ctx context.Context, filter dto.TransactionFilter) ([]domain.InboundHeader, int, error) {
	dataset := r.inboundHeaders()
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "h.trx_in_no", "s.supplier_name"))
	}
	if filter.WarehouseID != "" {
		dataset = dataset.Where(goqu.I("h.whs_id").Eq(filter.WarehouseID))
	}
	if filter.Status != "" {
		dataset = dataset.Where(goqu.I("h.status").Eq(filter.Status))
	}
	if filter.StartDate != "" {
		dataset = dataset.Where(goqu.I("h.trx_in_date").Gte(filter.StartDate))
	}
	if filter.EndDate != "" {
		dataset = dataset.Where(goqu.I("h.trx_in_date").Lte(filter.EndDate))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	dataset = sortRows(dataset, filter.ListRequest, inboundSortColumns, goqu.I("h.created_at").Desc(), "h.trx_in_pk")
	var result []domain.InboundHeader
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r inboundRepository) GetHeaderByID(ctx context.Context, id string) (domain.InboundHeader, error) {
	var result domain.InboundHeader
	_, err := r.inboundHeaders().Where(goqu.I("h.trx_in_pk").Eq(id)).ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r inboundRepository) CreateHeader(ctx context.Context, tx domain.Transaction, header *domain.InboundHeader) error {
	_, err := execInTransaction(ctx, tx,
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

// UpdateHeaderStatus only changes a transaction that is still active, so of two
// concurrent cancellations exactly one succeeds.
func (r inboundRepository) UpdateHeaderStatus(ctx context.Context, tx domain.Transaction, header *domain.InboundHeader) error {
	result, err := execInTransaction(ctx, tx,
		`UPDATE inbound_headers
		 SET status = $1, cancelled_at = $2, cancelled_by = $3, cancellation_reason = $4, updated_at = $5
		 WHERE trx_in_pk = $6 AND status = 'ACTIVE'`,
		header.Status,
		nullTimeValue(header.CancelledAt),
		nullStringValue(header.CancelledBy),
		header.CancellationReason,
		header.UpdatedAt.Time,
		header.TrxInPK,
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

func (r inboundRepository) GetDetailsByHeaderID(ctx context.Context, headerID string) ([]domain.InboundDetail, error) {
	return r.GetDetailsByHeaderIDs(ctx, []string{headerID})
}

func (r inboundRepository) GetDetailsByHeaderIDs(ctx context.Context, headerIDs []string) ([]domain.InboundDetail, error) {
	if len(headerIDs) == 0 {
		return nil, nil
	}
	var result []domain.InboundDetail
	err := r.db.From(goqu.T("inbound_details").As("d")).
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("d.trx_in_d_product_id")))).
		Where(goqu.I("d.trx_in_idf").In(headerIDs)).
		Order(goqu.I("p.product_name").Asc(), goqu.I("d.trx_in_d_pk").Asc()).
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
		).
		ScanStructsContext(ctx, &result)
	return result, translateError(err)
}

func (r inboundRepository) CreateDetail(ctx context.Context, tx domain.Transaction, detail *domain.InboundDetail) error {
	_, err := execInTransaction(ctx, tx,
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

func (r inboundRepository) inboundHeaders() *goqu.SelectDataset {
	return r.db.From(goqu.T("inbound_headers").As("h")).
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("h.whs_id")))).
		LeftJoin(goqu.T("suppliers").As("s"), goqu.On(goqu.I("s.supplier_pk").Eq(goqu.I("h.trx_in_suppl_id")))).
		Select(
			goqu.I("h.trx_in_pk"),
			goqu.I("h.trx_in_no"),
			goqu.I("h.whs_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("h.trx_in_date"),
			goqu.I("h.trx_in_suppl_id"),
			goqu.I("s.supplier_name"),
			textOrEmpty("h.trx_in_notes").As("trx_in_notes"),
			goqu.I("h.status"),
			goqu.I("h.cancelled_at"),
			goqu.I("h.cancelled_by"),
			textOrEmpty("h.cancellation_reason").As("cancellation_reason"),
			goqu.I("h.created_at"),
			goqu.I("h.updated_at"),
		)
}
