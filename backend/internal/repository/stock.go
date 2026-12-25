package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type stockRepository struct {
	domain.TransactionManager
	db *goqu.Database
}

func NewStock(con *sql.DB) domain.StockRepository {
	return &stockRepository{
		TransactionManager: NewTransactionManager(con),
		db:                 goqu.New(goquDialect, con),
	}
}

func (r stockRepository) GetBalanceForUpdate(ctx context.Context, tx domain.Transaction, productID string, warehouseID string) (int, error) {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return 0, err
	}

	// Materialize a zero balance before locking: SELECT FOR UPDATE alone cannot
	// lock a missing row, allowing concurrent first receipts to overwrite stock.
	_, err = sqlTx.ExecContext(ctx, `INSERT INTO stocks
		(product_id, warehouse_id, total_pcs, created_at, updated_at)
		VALUES ($1, $2, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (product_id, warehouse_id) DO NOTHING`, productID, warehouseID)
	if err != nil {
		return 0, translateError(err)
	}
	var balance int
	err = sqlTx.QueryRowContext(ctx,
		`SELECT total_pcs FROM stocks WHERE product_id = $1 AND warehouse_id = $2 FOR UPDATE`,
		productID,
		warehouseID,
	).Scan(&balance)
	return balance, translateError(err)
}

func (r stockRepository) UpsertBalance(ctx context.Context, tx domain.Transaction, stock domain.Stock) error {
	_, err := execInTransaction(ctx, tx,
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
	_, err := execInTransaction(ctx, tx,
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

func (r stockRepository) GetStock(ctx context.Context, filter dto.StockFilter) ([]dto.StockData, int, error) {
	dataset := r.stockPerWarehouse(filter)
	if filter.WarehouseID == "" && filter.ProductID == "" {
		dataset = r.stockPerProduct()
	}
	if filter.Search != "" {
		dataset = dataset.Where(matchesAny(filter.Search, "p.product_name", "p.sku"))
	}

	// Count the wrapped query because the per-product variant is grouped.
	total, err := countRows(ctx, r.db.From(dataset.As("stock")))
	if err != nil {
		return nil, 0, err
	}

	sortable := map[string]string{
		"productSku":    "product_sku",
		"productName":   "product_name",
		"warehouseName": "warehouse_name",
		"totalPcs":      "total_pcs",
		"updatedAt":     "updated_at",
	}
	dataset = sortRows(r.db.From(dataset.As("stock")), filter.ListRequest, sortable, goqu.I("product_name").Asc(), "product_id").
		OrderAppend(goqu.I("warehouse_name").Asc())
	var result []dto.StockData
	err = paginate(dataset, filter.Page, filter.Limit).ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

// stockPerProduct lists every product, including those never stocked, with its
// balance summed over all warehouses.
func (r stockRepository) stockPerProduct() *goqu.SelectDataset {
	total := goqu.L("COALESCE(SUM(s.total_pcs), 0)")
	return r.db.From(goqu.T("products").As("p")).
		LeftJoin(goqu.T("stocks").As("s"), goqu.On(goqu.I("s.product_id").Eq(goqu.I("p.product_pk")))).
		Select(append(
			stockColumns(total, goqu.L("MAX(s.updated_at)")),
			goqu.L("''").As("warehouse_id"),
			goqu.L("''").As("warehouse_name"),
		)...).
		GroupBy(goqu.I("p.product_pk"))
}

func (r stockRepository) stockPerWarehouse(filter dto.StockFilter) *goqu.SelectDataset {
	dataset := r.db.From(goqu.T("stocks").As("s")).
		Join(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("s.product_id")))).
		Join(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("s.warehouse_id")))).
		Select(append(
			stockColumns(goqu.L("s.total_pcs"), goqu.L("s.updated_at")),
			goqu.L("s.warehouse_id::text").As("warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
		)...)
	if filter.WarehouseID != "" {
		dataset = dataset.Where(goqu.I("s.warehouse_id").Eq(filter.WarehouseID))
	}
	if filter.ProductID != "" {
		dataset = dataset.Where(goqu.I("s.product_id").Eq(filter.ProductID))
	}
	return dataset
}

func stockColumns(totalPcs exp.LiteralExpression, updatedAt exp.LiteralExpression) []any {
	return []any{
		goqu.I("p.product_pk").As("product_id"),
		goqu.I("p.sku").As("product_sku"),
		goqu.I("p.product_name").As("product_name"),
		goqu.I("p.min_stock_pcs"),
		goqu.L("? / p.pcs_per_dus", totalPcs).As("qty_dus"),
		goqu.L("? % p.pcs_per_dus", totalPcs).As("qty_pcs"),
		totalPcs.As("total_pcs"),
		updatedAt.As("updated_at"),
	}
}

func (r stockRepository) GetMutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, int, error) {
	dataset := r.db.From(goqu.T("stock_mutations").As("m")).
		Join(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("m.product_id")))).
		Join(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("m.warehouse_id")))).
		Where(createdBetween("m.created_at", filter.StartDate, filter.EndDate)...)
	if filter.ProductID != "" {
		dataset = dataset.Where(goqu.I("m.product_id").Eq(filter.ProductID))
	}
	if filter.WarehouseID != "" {
		dataset = dataset.Where(goqu.I("m.warehouse_id").Eq(filter.WarehouseID))
	}
	if filter.Source != "" {
		dataset = dataset.Where(goqu.I("m.mutation_source").Eq(filter.Source))
	}

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	var result []dto.StockMutationData
	err = paginate(dataset, filter.Page, filter.Limit).
		Order(goqu.I("m.created_at").Desc(), goqu.I("m.mutation_pk").Asc()).
		Select(
			goqu.I("m.mutation_pk"),
			goqu.I("m.mutation_source").As("trx_type"),
			goqu.I("m.reference_no").As("trx_no"),
			goqu.I("m.reference_id"),
			goqu.I("m.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("m.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name").As("product_name"),
			// Truncating division keeps the sign, so dus and pcs always add up to
			// total_pcs for outgoing quantities too.
			goqu.L("m.qty_pcs / p.pcs_per_dus").As("qty_dus"),
			goqu.L("m.qty_pcs % p.pcs_per_dus").As("qty_pcs"),
			goqu.I("m.qty_pcs").As("total_pcs"),
			goqu.I("m.balance_after_pcs"),
			goqu.I("m.created_at"),
		).
		ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}
