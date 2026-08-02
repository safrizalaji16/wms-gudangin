package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type stockOpnameRepository struct {
	db *goqu.Database
}

func NewStockOpname(con *sql.DB) domain.StockOpnameRepository {
	return &stockOpnameRepository{db: goqu.New("default", con)}
}

func (r stockOpnameRepository) CreateHeader(ctx context.Context, tx domain.Transaction, opname domain.StockOpname) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}

	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO stock_opnames
		 (opname_pk, opname_no, warehouse_id, status, note, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		opname.OpnamePK,
		opname.OpnameNo,
		opname.WarehouseID,
		opname.Status,
		opname.Note,
		nullStringValue(opname.CreatedBy),
		opname.CreatedAt.Time,
		opname.UpdatedAt.Time,
	)
	return err
}

func (r stockOpnameRepository) CreateItem(ctx context.Context, tx domain.Transaction, item domain.StockOpnameItem) error {
	sqlTx, err := sqlTransaction(tx)
	if err != nil {
		return err
	}

	_, err = sqlTx.ExecContext(
		ctx,
		`INSERT INTO stock_opname_items
		 (opname_item_pk, opname_id, product_id, system_pcs, counted_pcs, difference_pcs, adjustment_id, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		item.OpnameItemPK,
		item.OpnameID,
		item.ProductID,
		item.SystemPcs,
		item.CountedPcs,
		item.DifferencePcs,
		nullStringValue(item.AdjustmentID),
		item.CreatedAt.Time,
	)
	return err
}

func (r stockOpnameRepository) GetAll(ctx context.Context, filter dto.HistoryFilter) ([]domain.StockOpname, int, error) {
	dataset := stockOpnameDataset(r.db.From(goqu.T("stock_opnames").As("a"))).
		Order(goqu.I("a.created_at").Desc())
	countDataset := r.db.From(goqu.T("stock_opnames").As("a"))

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

	var result []domain.StockOpname
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (r stockOpnameRepository) GetByID(ctx context.Context, id string) (result domain.StockOpname, err error) {
	dataset := stockOpnameDataset(r.db.From(goqu.T("stock_opnames").As("a"))).
		Where(goqu.I("a.opname_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (r stockOpnameRepository) GetItemsByOpnameID(ctx context.Context, opnameID string) (result []domain.StockOpnameItem, err error) {
	dataset := r.db.From(goqu.T("stock_opname_items").As("i")).
		LeftJoin(goqu.T("products").As("p"), goqu.On(goqu.I("p.product_pk").Eq(goqu.I("i.product_id")))).
		Where(goqu.I("i.opname_id").Eq(opnameID)).
		Select(
			goqu.I("i.opname_item_pk"),
			goqu.I("i.opname_id"),
			goqu.I("i.product_id"),
			goqu.I("p.sku").As("product_sku"),
			goqu.I("p.product_name"),
			goqu.I("i.system_pcs"),
			goqu.I("i.counted_pcs"),
			goqu.I("i.difference_pcs"),
			goqu.I("i.adjustment_id"),
			goqu.I("i.created_at"),
		)
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func stockOpnameDataset(dataset *goqu.SelectDataset) *goqu.SelectDataset {
	return dataset.
		LeftJoin(goqu.T("warehouses").As("w"), goqu.On(goqu.I("w.whs_pk").Eq(goqu.I("a.warehouse_id")))).
		LeftJoin(goqu.T("users").As("u"), goqu.On(goqu.I("u.user_pk").Eq(goqu.I("a.created_by")))).
		Select(
			goqu.I("a.opname_pk"),
			goqu.I("a.opname_no"),
			goqu.I("a.warehouse_id"),
			goqu.I("w.whs_name").As("warehouse_name"),
			goqu.I("a.status"),
			goqu.I("a.note"),
			goqu.I("a.created_by"),
			goqu.I("u.name").As("created_by_name"),
			goqu.I("u.email").As("created_by_email"),
			goqu.I("a.created_at"),
			goqu.I("a.updated_at"),
		)
}
