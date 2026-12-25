package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type stockAdjustmentRepository struct {
	db *goqu.Database
}

func NewStockAdjustment(con *sql.DB) domain.StockAdjustmentRepository {
	return &stockAdjustmentRepository{db: goqu.New(goquDialect, con)}
}

func (r stockAdjustmentRepository) CreateHeader(ctx context.Context, tx domain.Transaction, adjustment domain.StockAdjustment) error {
	_, err := execInTransaction(ctx, tx,
		`INSERT INTO stock_adjustments
		 (adjustment_pk, adjustment_no, warehouse_id, note, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		adjustment.AdjustmentPK,
		adjustment.AdjustmentNo,
		adjustment.WarehouseID,
		adjustment.Note,
		nullStringValue(adjustment.CreatedBy),
		adjustment.CreatedAt.Time,
		adjustment.UpdatedAt.Time,
	)
	return err
}

func (r stockAdjustmentRepository) CreateItem(ctx context.Context, tx domain.Transaction, item domain.StockAdjustmentItem) error {
	_, err := execInTransaction(ctx, tx,
		`INSERT INTO stock_adjustment_items
		 (adjustment_item_pk, adjustment_id, product_id, qty_pcs, balance_after_pcs, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		item.AdjustmentItemPK,
		item.AdjustmentID,
		item.ProductID,
		item.QtyPcs,
		item.BalanceAfterPcs,
		item.CreatedAt.Time,
	)
	return err
}

func (r stockAdjustmentRepository) GetAll(ctx context.Context, filter dto.HistoryFilter) ([]domain.StockAdjustment, int, error) {
	dataset := stockAdjustmentDataset(r.db.From(goqu.T("stock_adjustments").As("a"))).
		Where(historyConditions(filter, "a.adjustment_no")...)

	total, err := countRows(ctx, dataset)
	if err != nil {
		return nil, 0, err
	}

	var result []domain.StockAdjustment
	err = paginate(dataset, filter.Page, filter.Limit).
		Order(goqu.I("a.created_at").Desc(), goqu.I("a.adjustment_pk").Asc()).
		ScanStructsContext(ctx, &result)
	return result, total, translateError(err)
}

func (r stockAdjustmentRepository) GetByID(ctx context.Context, id string) (result domain.StockAdjustment, err error) {
	dataset := stockAdjustmentDataset(r.db.From(goqu.T("stock_adjustments").As("a"))).
		Where(goqu.I("a.adjustment_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return result, translateError(err)
}

func (r stockAdjustmentRepository) GetItemsByAdjustmentID(ctx context.Context, adjustmentID string) (result []domain.StockAdjustmentItem, err error) {
	dataset := r.db.From(goqu.T("stock_adjustment_items").As("i")).
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("i.product_id")))).
		Where(goqu.I("i.adjustment_id").Eq(adjustmentID)).
		Select(
			goqu.I("i.adjustment_item_pk"),
			goqu.I("i.adjustment_id"),
			goqu.I("i.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name"),
			goqu.I("i.qty_pcs"),
			goqu.I("i.balance_after_pcs"),
			goqu.I("i.created_at"),
		)
	err = dataset.Order(goqu.I("p.product_name").Asc()).ScanStructsContext(ctx, &result)
	return result, translateError(err)
}

// historyConditions filters documents aliased as "a" that belong to a warehouse.
func historyConditions(filter dto.HistoryFilter, numberColumn string) []exp.Expression {
	conditions := createdBetween("a.created_at", filter.StartDate, filter.EndDate)
	if filter.WarehouseID != "" {
		conditions = append(conditions, goqu.I("a.warehouse_id").Eq(filter.WarehouseID))
	}
	if filter.Search != "" {
		conditions = append(conditions, matchesAny(filter.Search, numberColumn, "a.note"))
	}
	return conditions
}

func stockAdjustmentDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("a.warehouse_id")))).
		LeftJoin(goqu.T("users").As("u"), goqu.On(goqu.I("u.user_pk").Eq(goqu.I("a.created_by")))).
		Select(
			goqu.I("a.adjustment_pk"),
			goqu.I("a.adjustment_no"),
			goqu.I("a.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			textOrEmpty("a.note").As("note"),
			goqu.I("a.created_by"),
			goqu.I("u.name").As("created_by_name"),
			goqu.I("u.email").As("created_by_email"),
			goqu.I("a.created_at"),
			goqu.I("a.updated_at"),
		)
}
