package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"errors"

	"github.com/doug-martin/goqu/v9"
)

type stockRepository struct {
	con *sql.DB
	db  *goqu.Database
}

func NewStock(con *sql.DB) domain.StockRepository {
	return &stockRepository{
		con: con,
		db:  goqu.New("default", con),
	}
}

func (r stockRepository) BeginTx(ctx context.Context) (domain.Transaction, error) {
	return r.con.BeginTx(ctx, nil)
}

func (r stockRepository) GetBalanceForUpdate(ctx context.Context, tx domain.Transaction, productID string, warehouseID string) (int, error) {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return 0, err
	}

	var balance int
	err = sqlTx.QueryRowContext(
		ctx,
		`SELECT total_pcs FROM stocks WHERE product_id = $1 AND warehouse_id = $2 FOR UPDATE`,
		productID,
		warehouseID,
	).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return balance, err
}

func (r stockRepository) GetBalance(ctx context.Context, productID string, warehouseID string) (int, error) {
	var balance int
	err := r.con.QueryRowContext(
		ctx,
		`SELECT total_pcs FROM stocks WHERE product_id = $1 AND warehouse_id = $2`,
		productID,
		warehouseID,
	).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return balance, err
}

func (r stockRepository) UpsertBalance(ctx context.Context, tx domain.Transaction, stock domain.Stock) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}

	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO stocks (product_id, warehouse_id, total_pcs, created_at, updated_at)
		 VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		 ON CONFLICT (product_id, warehouse_id)
		 DO UPDATE SET total_pcs = EXCLUDED.total_pcs, updated_at = CURRENT_TIMESTAMP`,
		stock.ProductID,
		stock.WarehouseID,
		stock.TotalPcs,
	)
	return err
}

func (r stockRepository) CreateMutation(ctx context.Context, tx domain.Transaction, mutation domain.StockMutation) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}
	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO stock_mutations
		 (mutation_pk, mutation_source, reference_id, reference_no, warehouse_id, product_id, qty_pcs, balance_after_pcs, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		mutation.MutationPK,
		mutation.MutationSource,
		mutation.ReferenceID,
		mutation.ReferenceNo,
		mutation.WarehouseID,
		mutation.ProductID,
		mutation.QtyPcs,
		mutation.BalanceAfterPcs,
		mutation.CreatedAt.Time,
	)
	return err
}

func (r stockRepository) GetGlobalStock(ctx context.Context) ([]dto.StockData, error) {
	var result []dto.StockData

	query := r.db.From(goqu.T("stocks").As("s")).
		Join(
			goqu.T("products").As("p"),
			goqu.On(goqu.I("p.product_pk").Eq(goqu.I("s.product_id"))),
		).
		Select(
			goqu.I("s.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name").As("product_name"),
			goqu.L("''").As("warehouse_id"),
			goqu.L("''").As("warehouse_name"),
			goqu.L("SUM(s.total_pcs) / NULLIF(p.pcs_per_dus, 0)").As("qty_dus"),
			goqu.L("SUM(s.total_pcs) % NULLIF(p.pcs_per_dus, 0)").As("qty_pcs"),
			goqu.L("SUM(s.total_pcs)").As("total_pcs"),
			goqu.L("MAX(s.updated_at)").As("updated_at"),
		).
		GroupBy(goqu.I("s.product_id"), goqu.I("p.sku"), goqu.I("p.product_name"), goqu.I("p.pcs_per_dus")).
		Order(goqu.I("p.product_name").Asc())

	err := query.ScanStructsContext(ctx, &result)
	return result, err
}

func (r stockRepository) GetStockByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error) {
	var result []dto.StockData

	query := r.db.From(goqu.T("stocks").As("s")).
		Join(
			goqu.T("products").As("p"),
			goqu.On(goqu.I("p.product_pk").Eq(goqu.I("s.product_id"))),
		).
		Join(
			goqu.T("warehouses").As("w"),
			goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("s.warehouse_id"))),
		).
		Where(goqu.I("s.warehouse_id").Eq(warehouseID)).
		Select(
			goqu.I("s.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name").As("product_name"),
			goqu.I("s.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.L("s.total_pcs / NULLIF(p.pcs_per_dus, 0)").As("qty_dus"),
			goqu.L("s.total_pcs % NULLIF(p.pcs_per_dus, 0)").As("qty_pcs"),
			goqu.I("s.total_pcs"),
			goqu.I("s.updated_at"),
		).
		Order(goqu.I("p.product_name").Asc())

	err := query.ScanStructsContext(ctx, &result)
	return result, err
}

func (r stockRepository) GetStockByProduct(ctx context.Context, productID string) ([]dto.StockData, error) {
	var result []dto.StockData

	query := r.db.From(goqu.T("stocks").As("s")).
		Join(
			goqu.T("products").As("p"),
			goqu.On(goqu.I("p.product_pk").Eq(goqu.I("s.product_id"))),
		).
		Join(
			goqu.T("warehouses").As("w"),
			goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("s.warehouse_id"))),
		).
		Where(goqu.I("s.product_id").Eq(productID)).
		Select(
			goqu.I("s.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name").As("product_name"),
			goqu.I("s.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.L("s.total_pcs / NULLIF(p.pcs_per_dus, 0)").As("qty_dus"),
			goqu.L("s.total_pcs % NULLIF(p.pcs_per_dus, 0)").As("qty_pcs"),
			goqu.I("s.total_pcs"),
			goqu.I("s.updated_at"),
		).
		Order(goqu.I("p.product_name").Asc())

	err := query.ScanStructsContext(ctx, &result)
	return result, err
}

func (r stockRepository) GetMutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, int, error) {
	var result []dto.StockMutationData

	query := r.db.From(goqu.T("stock_mutations").As("m")).
		Join(
			goqu.T("products").As("p"),
			goqu.On(goqu.I("p.product_pk").Eq(goqu.I("m.product_id"))),
		).
		Join(
			goqu.T("warehouses").As("w"),
			goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("m.warehouse_id"))),
		).
		Select(
			goqu.I("m.mutation_source").As("trx_type"),
			goqu.I("m.reference_no").As("trx_no"),
			goqu.I("m.reference_id"),
			goqu.I("m.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("m.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name").As("product_name"),
			goqu.L("m.qty_pcs").As("total_pcs"),
			goqu.L("0").As("qty_dus"),
			goqu.I("m.qty_pcs").As("qty_pcs"),
			goqu.I("m.balance_after_pcs"),
			goqu.I("m.created_at"),
		).
		Order(goqu.I("m.created_at").Desc())
	countQuery := r.db.From(goqu.T("stock_mutations").As("m"))

	if filter.ProductID != "" {
		condition := goqu.I("m.product_id").Eq(filter.ProductID)
		query = query.Where(condition)
		countQuery = countQuery.Where(condition)
	}
	if filter.WarehouseID != "" {
		condition := goqu.I("m.warehouse_id").Eq(filter.WarehouseID)
		query = query.Where(condition)
		countQuery = countQuery.Where(condition)
	}
	if filter.StartDate != "" {
		condition := goqu.I("m.created_at").Gte(filter.StartDate)
		query = query.Where(condition)
		countQuery = countQuery.Where(condition)
	}
	if filter.EndDate != "" {
		condition := goqu.I("m.created_at").Lte(filter.EndDate)
		query = query.Where(condition)
		countQuery = countQuery.Where(condition)
	}

	var total int
	_, err := countQuery.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.Page > 0 && filter.Limit > 0 {
		offset := uint((filter.Page - 1) * filter.Limit)
		query = query.Limit(uint(filter.Limit)).Offset(offset)
	}

	err = query.ScanStructsContext(ctx, &result)
	return result, total, err
}
