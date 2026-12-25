package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type dashboardRepository struct {
	db *goqu.Database
}

func NewDashboard(con *sql.DB) domain.DashboardRepository {
	return &dashboardRepository{db: goqu.New(goquDialect, con)}
}

const productStockQuery = `
	SELECT p.product_pk, p.sku, p.product_name, p.min_stock_pcs, COALESCE(SUM(s.total_pcs), 0) AS total_pcs
	FROM products p
	LEFT JOIN stocks s ON s.product_id = p.product_pk
	GROUP BY p.product_pk`

func (r dashboardRepository) GetTotals(ctx context.Context) (dto.DashboardTotals, error) {
	var result dto.DashboardTotals
	_, err := r.db.ScanStructContext(ctx, &result, `
		WITH product_stock AS (`+productStockQuery+`)
		SELECT
			(SELECT COUNT(*) FROM products) AS products,
			(SELECT COUNT(*) FROM warehouses) AS warehouses,
			(SELECT COUNT(*) FROM suppliers) AS suppliers,
			(SELECT COUNT(*) FROM customers) AS customers,
			(SELECT COALESCE(SUM(total_pcs), 0) FROM product_stock) AS stock_pcs,
			(SELECT COUNT(*) FROM product_stock WHERE total_pcs > 0 AND total_pcs <= min_stock_pcs) AS low_stock,
			(SELECT COUNT(*) FROM product_stock WHERE total_pcs = 0) AS empty_stock`)
	return result, translateError(err)
}

func (r dashboardRepository) GetLowStock(ctx context.Context, limit int) ([]dto.LowStockData, error) {
	var result []dto.LowStockData
	err := r.db.ScanStructsContext(ctx, &result, `
		WITH product_stock AS (`+productStockQuery+`)
		SELECT product_pk AS product_id, sku AS product_sku, product_name, total_pcs, min_stock_pcs
		FROM product_stock
		WHERE total_pcs = 0 OR total_pcs <= min_stock_pcs
		ORDER BY total_pcs::numeric / GREATEST(min_stock_pcs, 1), product_name
		LIMIT $1`, limit)
	return result, translateError(err)
}

func (r dashboardRepository) GetDailyMovement(ctx context.Context, days int) ([]dto.StockMovementData, error) {
	var result []dto.StockMovementData
	err := r.db.ScanStructsContext(ctx, &result, `
		SELECT
			to_char(d.day, 'YYYY-MM-DD') AS movement_date,
			COALESCE(SUM(m.qty_pcs) FILTER (WHERE m.qty_pcs > 0), 0) AS in_pcs,
			COALESCE(-SUM(m.qty_pcs) FILTER (WHERE m.qty_pcs < 0), 0) AS out_pcs
		FROM generate_series(CURRENT_DATE - ($1::int - 1), CURRENT_DATE, INTERVAL '1 day') AS d(day)
		LEFT JOIN stock_mutations m ON m.created_at >= d.day AND m.created_at < d.day + INTERVAL '1 day'
		GROUP BY d.day
		ORDER BY d.day`, days)
	return result, translateError(err)
}
