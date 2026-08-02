package repository

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

type warehouseRepository struct {
	db *goqu.Database
}

func NewWarehouse(con *sql.DB) domain.WarehouseRepository {
	return &warehouseRepository{
		db: goqu.New("default", con),
	}
}

func (w warehouseRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Warehouse, int, error) {
	dataset := w.db.From("warehouses").Order(goqu.C("whs_name").Asc())
	countDataset := w.db.From("warehouses")

	if filter.Search != "" {
		condition := goqu.C("whs_name").ILike("%" + filter.Search + "%")
		dataset = dataset.Where(condition)
		countDataset = countDataset.Where(condition)
	}

	var total int
	_, err := countDataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	if err != nil {
		return nil, 0, err
	}

	if filter.HasPagination() {
		offset := uint((filter.Page - 1) * filter.Limit)
		dataset = dataset.Limit(uint(filter.Limit)).Offset(offset)
	}

	var result []domain.Warehouse
	err = dataset.ScanStructsContext(ctx, &result)
	return result, total, err
}

func (w warehouseRepository) GetByID(ctx context.Context, id string) (result domain.Warehouse, err error) {
	dataset := w.db.From("warehouses").Where(goqu.C("whs_pk").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (w warehouseRepository) Create(ctx context.Context, warehouse *domain.Warehouse) (domain.Warehouse, error) {
	var result domain.Warehouse

	ds := w.db.Insert("warehouses").
		Rows(warehouse).
		Returning(
			goqu.C("whs_pk"),
			goqu.C("whs_name"),
			goqu.C("created_at"),
			goqu.C("updated_at"),
		)

	_, err := ds.Executor().ScanStructContext(ctx, &result)
	if err != nil {
		return domain.Warehouse{}, err
	}

	return result, nil
}

func (w warehouseRepository) Update(ctx context.Context, warehouse *domain.Warehouse) error {
	exceutor := w.db.Update("warehouses").Set(warehouse).Where(goqu.C("whs_pk").Eq(warehouse.WarehousePK)).Executor()
	_, err := exceutor.ExecContext(ctx)
	return err
}

func (w warehouseRepository) Delete(ctx context.Context, id string) error {
	executor := w.db.Delete("warehouses").Where(goqu.C("whs_pk").Eq(id)).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}
