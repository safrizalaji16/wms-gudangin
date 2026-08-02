package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type stockAdjustmentRepository struct {
	db *goqu.Database
}

func NewStockAdjustment(con *sql.DB) domain.StockAdjustmentRepository {
	return &stockAdjustmentRepository{db: goqu.New("default", con)}
}

func (r stockAdjustmentRepository) CreateHeader(ctx context.Context, tx domain.Transaction, adjustment domain.StockAdjustment) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}

	_, err = sqlTx.ExecContext(
		ctx,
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
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}

	_, err = sqlTx.ExecContext(
		ctx,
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
		Order(goqu.I("a.created_at").Desc())
	countDataset := r.db.From(goqu.T("stock_adjustments").As("a"))

	dataset, countDataset = applyHistoryFilter(dataset, countDataset, filter)

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.Page > 0 && filter.Limit > 0 {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.StockAdjustment
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (r stockAdjustmentRepository) GetByID(ctx context.Context, id string) (result domain.StockAdjustment, err error) {
	dataset := stockAdjustmentDataset(r.db.From(goqu.T("stock_adjustments").As("a"))).
		Where(goqu.I("a.adjustment_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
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
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func applyHistoryFilter(dataset *goqu.SelectDataset, countDataset *goqu.SelectDataset, filter dto.HistoryFilter) (*goqu.SelectDataset, *goqu.SelectDataset) {
	if filter.WarehouseID != "" {
		condition := goqu.I("a.warehouse_id").Eq(filter.WarehouseID)
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}
	if filter.StartDate != "" {
		condition := goqu.I("a.created_at").Gte(filter.StartDate)
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}
	if filter.EndDate != "" {
		condition := goqu.I("a.created_at").Lte(filter.EndDate)
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}
	return dataset, countDataset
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
			goqu.I("a.note"),
			goqu.I("a.created_by"),
			goqu.I("u.name").As("created_by_name"),
			goqu.I("u.email").As("created_by_email"),
			goqu.I("a.created_at"),
			goqu.I("a.updated_at"),
		)
}
