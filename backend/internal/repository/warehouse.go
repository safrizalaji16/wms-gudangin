package repository

import (
	"backend/domain"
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

func (w warehouseRepository) GetAll(ctx context.Context) (result []domain.Warehouse, err error) {
	dataset := w.db.From("warehouses")
	err = dataset.ScanStructsContext(ctx, &result)
	return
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
