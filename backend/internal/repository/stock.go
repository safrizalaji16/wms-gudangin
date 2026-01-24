package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type stockRepository struct {
	db *goqu.Database
}

func NewStock(con *sql.DB) domain.StockRepository {
	return &stockRepository{
		db: goqu.New("default", con),
	}
}

// GLOBAL STOCK (SEMUA GUDANG)
func (r stockRepository) GetGlobalStock(ctx context.Context) ([]dto.StockData, error) {
	var result []dto.StockData

	inbound := goqu.From("inbound_details").
		Select(
			goqu.C("trx_in_d_product_id").As("product_id"),
			goqu.C("trx_in_d_qty_dus").As("qty_dus"),
			goqu.C("trx_in_d_qty_pcs").As("qty_pcs"),
			goqu.V("NULL").As("warehouse_id"),
		)

	outbound := goqu.From("outbound_details").
		Select(
			goqu.C("trx_out_d_product_id").As("product_id"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_dus")).As("qty_dus"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_pcs")).As("qty_pcs"),
			goqu.V("NULL").As("warehouse_id"),
		)

	unionDS := inbound.UnionAll(outbound)

	ds := r.db.From(unionDS.As("x")).
		Select(
			goqu.C("product_id"),
			goqu.L("SUM(qty_dus)").As("qty_dus"),
			goqu.L("SUM(qty_pcs)").As("qty_pcs"),
		).
		GroupBy(goqu.C("product_id"))

	final := r.db.From(ds.As("s")).
		Join(goqu.T("products"),
			goqu.On(goqu.C("product_pk").Eq(goqu.I("s.product_id")))).
		Select(
			goqu.I("s.product_id"),
			goqu.L("''").As("warehouse_id"),
			goqu.C("products.product_name"),
			goqu.I("s.qty_dus"),
			goqu.I("s.qty_pcs"),
			goqu.L("CURRENT_TIMESTAMP").As("updated_at"),
		)

	err := final.ScanStructsContext(ctx, &result)
	return result, err
}

// STOCK PER GUDANG
func (r stockRepository) GetStockByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error) {
	var result []dto.StockData

	inbound := r.db.From("inbound_details").
		Join(goqu.T("inbound_headers"),
			goqu.On(goqu.C("trx_in_pk").Eq(goqu.C("trx_in_idf")))).
		Where(goqu.C("inbound_headers.whs_id").Eq(warehouseID)).
		Select(
			goqu.C("trx_in_d_product_id").As("product_id"),
			goqu.C("inbound_headers.whs_id").As("warehouse_id"),
			goqu.C("trx_in_d_qty_dus").As("qty_dus"),
			goqu.C("trx_in_d_qty_pcs").As("qty_pcs"),
		)

	outbound := r.db.From("outbound_details").
		Join(goqu.T("outbound_headers"),
			goqu.On(goqu.C("trx_out_pk").Eq(goqu.C("trx_out_idf")))).
		Where(goqu.C("outbound_headers.whs_id").Eq(warehouseID)).
		Select(
			goqu.C("trx_out_d_product_id").As("product_id"),
			goqu.C("outbound_headers.whs_id").As("warehouse_id"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_dus")).As("qty_dus"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_pcs")).As("qty_pcs"),
		)

	unionDS := inbound.UnionAll(outbound)

	ds := r.db.From(unionDS.As("x")).
		Select(
			goqu.C("warehouse_id"),
			goqu.C("product_id"),
			goqu.L("SUM(qty_dus)").As("qty_dus"),
			goqu.L("SUM(qty_pcs)").As("qty_pcs"),
		).
		GroupBy(goqu.C("warehouse_id"), goqu.C("product_id"))

	final := r.db.From(ds.As("s")).
		Join(goqu.T("products"),
			goqu.On(goqu.C("product_pk").Eq(goqu.I("s.product_id")))).
		Select(
			goqu.I("s.warehouse_id"),
			goqu.I("s.product_id"),
			goqu.C("products.product_name"),
			goqu.I("s.qty_dus"),
			goqu.I("s.qty_pcs"),
			goqu.L("CURRENT_TIMESTAMP").As("updated_at"),
		)

	err := final.ScanStructsContext(ctx, &result)
	return result, err
}

// STOCK PER PRODUK
func (r stockRepository) GetStockByProduct(ctx context.Context, productID string) ([]dto.StockData, error) {
	var result []dto.StockData

	inbound := r.db.From("inbound_details").
		Join(goqu.T("inbound_headers"),
			goqu.On(goqu.C("trx_in_pk").Eq(goqu.C("trx_in_idf")))).
		Where(goqu.C("trx_in_d_product_id").Eq(productID)).
		Select(
			goqu.C("inbound_headers.whs_id").As("warehouse_id"),
			goqu.C("trx_in_d_product_id").As("product_id"),
			goqu.C("trx_in_d_qty_dus").As("qty_dus"),
			goqu.C("trx_in_d_qty_pcs").As("qty_pcs"),
		)

	outbound := r.db.From("outbound_details").
		Join(goqu.T("outbound_headers"),
			goqu.On(goqu.C("trx_out_pk").Eq(goqu.C("trx_out_idf")))).
		Where(goqu.C("trx_out_d_product_id").Eq(productID)).
		Select(
			goqu.C("outbound_headers.whs_id").As("warehouse_id"),
			goqu.C("trx_out_d_product_id").As("product_id"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_dus")).As("qty_dus"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_pcs")).As("qty_pcs"),
		)

	unionDS := inbound.UnionAll(outbound)

	ds := r.db.From(unionDS.As("x")).
		Select(
			goqu.C("warehouse_id"),
			goqu.C("product_id"),
			goqu.L("SUM(qty_dus)").As("qty_dus"),
			goqu.L("SUM(qty_pcs)").As("qty_pcs"),
		).
		GroupBy(goqu.C("warehouse_id"), goqu.C("product_id"))

	final := r.db.From(ds.As("s")).
		Join(goqu.T("products"),
			goqu.On(goqu.C("product_pk").Eq(goqu.I("s.product_id")))).
		Select(
			goqu.I("s.warehouse_id"),
			goqu.I("s.product_id"),
			goqu.C("products.product_name"),
			goqu.I("s.qty_dus"),
			goqu.I("s.qty_pcs"),
			goqu.L("CURRENT_TIMESTAMP").As("updated_at"),
		)

	err := final.ScanStructsContext(ctx, &result)
	return result, err
}

// MUTATION
func (r stockRepository) GetMutation(ctx context.Context, f dto.StockMutationFilter) ([]dto.StockMutationData, error) {
	var result []dto.StockMutationData

	inbound := r.db.From("inbound_details").
		Join(goqu.T("inbound_headers"),
			goqu.On(goqu.C("trx_in_pk").Eq(goqu.C("trx_in_idf")))).
		Select(
			goqu.V("'inbound'").As("trx_type"),
			goqu.C("inbound_headers.trx_in_no").As("trx_no"),
			goqu.C("inbound_headers.whs_id").As("warehouse_id"),
			goqu.C("trx_in_d_product_id").As("product_id"),
			goqu.C("trx_in_d_qty_dus").As("qty_dus"),
			goqu.C("trx_in_d_qty_pcs").As("qty_pcs"),
			goqu.C("inbound_headers.created_at").As("created_at"),
		)

	outbound := r.db.From("outbound_details").
		Join(goqu.T("outbound_headers"),
			goqu.On(goqu.C("trx_out_pk").Eq(goqu.C("trx_out_idf")))).
		Select(
			goqu.V("'outbound'").As("trx_type"),
			goqu.C("outbound_headers.trx_out_no").As("trx_no"),
			goqu.C("outbound_headers.whs_id").As("warehouse_id"),
			goqu.C("trx_out_d_product_id").As("product_id"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_dus")).As("qty_dus"),
			goqu.L("(? * -1)", goqu.C("trx_out_d_qty_pcs")).As("qty_pcs"),
			goqu.C("outbound_headers.created_at").As("created_at"),
		)

	unionDS := inbound.UnionAll(outbound)

	ds := r.db.From(unionDS.As("x"))

	if f.ProductID != "" {
		ds = ds.Where(goqu.C("product_id").Eq(f.ProductID))
	}
	if f.WarehouseID != "" {
		ds = ds.Where(goqu.C("warehouse_id").Eq(f.WarehouseID))
	}
	if f.StartDate != "" {
		ds = ds.Where(goqu.C("created_at").Gte(f.StartDate))
	}
	if f.EndDate != "" {
		ds = ds.Where(goqu.C("created_at").Lte(f.EndDate))
	}

	err := ds.ScanStructsContext(ctx, &result)
	return result, err
}
